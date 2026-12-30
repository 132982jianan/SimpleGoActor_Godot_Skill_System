<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue';
import { useWorldStore, type ClientEntity } from '../../stores/worldStore';
import { lubanTables, parseMapPortals, parseMapWalls, type ParsedPortal } from '../../config/lubanLoader';

const emit = defineEmits<{
  (e: 'nearPortalChange', portal: ParsedPortal | null): void;
}>();

const worldStore = useWorldStore();
const canvasRef = ref<HTMLCanvasElement | null>(null);

const keys = new Set<string>();
let rafId = 0;
let lastFrameMs = 0;
let lastMoveSendMs = 0;
let lastSentDirX = 0;
let lastSentDirY = 0;

const cam = { x: 0, y: 0 };
const mouseScreen = { x: 640, y: 360 };
const mouseWorld = { x: 800, y: 500 };
let hoveredPortalId = 0;
let nearPortalId = 0;

function getAimState() {
  const me = worldStore.me;
  if (!me) {
    return { aimX: mouseWorld.x, aimY: mouseWorld.y, dirX: 1, dirY: 0, targetEntityId: worldStore.selectedEntityId };
  }
  const dx = mouseWorld.x - me.renderX;
  const dy = mouseWorld.y - me.renderY;
  const dist = Math.hypot(dx, dy);
  const dirX = dist > 1 ? dx / dist : Math.cos(me.facing || 0);
  const dirY = dist > 1 ? dy / dist : Math.sin(me.facing || 0);
  return {
    aimX: mouseWorld.x,
    aimY: mouseWorld.y,
    dirX,
    dirY,
    targetEntityId: worldStore.selectedEntityId,
  };
}

defineExpose({ getAimState });

function isTypingTarget(el: EventTarget | null): boolean {
  if (!(el instanceof HTMLElement)) return false;
  const tag = el.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || el.isContentEditable;
}

function onKeyDown(e: KeyboardEvent): void {
  if (isTypingTarget(e.target)) return;
  const k = e.key.toLowerCase();
  if (k === 'w' || k === 'a' || k === 's' || k === 'd' || k === 'arrowup' || k === 'arrowdown' || k === 'arrowleft' || k === 'arrowright') {
    keys.add(k);
  }
  if (k === 'e') {
    const mapCfg = worldStore.currentMapConfig;
    const me = worldStore.me;
    if (mapCfg && me) {
      const portals = parseMapPortals(mapCfg.portals);
      for (const p of portals) {
        if (Math.hypot(p.x - me.renderX, p.y - me.renderY) <= 130) {
          void worldStore.changeMap(p.targetMapId, p.id);
          return;
        }
      }
    }
  }
  if (k === 'escape') {
    worldStore.previewAbilityId = 0;
  }
}

function onKeyUp(e: KeyboardEvent): void {
  const k = e.key.toLowerCase();
  keys.delete(k);
}

function onBlur(): void {
  keys.clear();
  if (lastSentDirX !== 0 || lastSentDirY !== 0) {
    lastSentDirX = 0;
    lastSentDirY = 0;
    worldStore.sendMove(0, 0, worldStore.me?.facing || 0);
  }
}

function onMouseMove(e: MouseEvent): void {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const rect = canvas.getBoundingClientRect();
  mouseScreen.x = e.clientX - rect.left;
  mouseScreen.y = e.clientY - rect.top;
  mouseWorld.x = mouseScreen.x + cam.x;
  mouseWorld.y = mouseScreen.y + cam.y;
}

function onMouseDown(e: MouseEvent): void {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const rect = canvas.getBoundingClientRect();
  mouseScreen.x = e.clientX - rect.left;
  mouseScreen.y = e.clientY - rect.top;
  mouseWorld.x = mouseScreen.x + cam.x;
  mouseWorld.y = mouseScreen.y + cam.y;

  // 右键：取消施法预览或取消引导
  if (e.button === 2) {
    if (worldStore.previewAbilityId > 0) {
      worldStore.previewAbilityId = 0;
    } else {
      void worldStore.cancelAbility();
    }
    return;
  }
  if (e.button !== 0) return;

  // 1. 若正处于施法预览态，左键确认施法
  if (worldStore.previewAbilityId > 0) {
    const abId = worldStore.previewAbilityId;
    worldStore.previewAbilityId = 0;
    const aim = getAimState();
    const clickedEnt = findEntityAt(mouseWorld.x, mouseWorld.y);
    void worldStore.castAbility(
      abId,
      aim.aimX,
      aim.aimY,
      aim.dirX,
      aim.dirY,
      clickedEnt ? clickedEnt.entityId : aim.targetEntityId,
    );
    return;
  }

  // 2. 点击传送阵（且角色距离较近时直接传送）
  const mapCfg = worldStore.currentMapConfig;
  const me = worldStore.me;
  if (mapCfg && me) {
    const portals = parseMapPortals(mapCfg.portals);
    for (const p of portals) {
      if (Math.hypot(p.x - mouseWorld.x, p.y - mouseWorld.y) <= 58) {
        if (Math.hypot(p.x - me.renderX, p.y - me.renderY) <= 180) {
          void worldStore.changeMap(p.targetMapId, p.id);
          return;
        }
      }
    }
  }

  // 3. 点选场景实体（用于定向技能与 GAS 调试面板观测）
  const hit = findEntityAt(mouseWorld.x, mouseWorld.y);
  if (hit) {
    worldStore.selectedEntityId = hit.entityId;
    if (worldStore.debugOpen) {
      void worldStore.subscribeDebug(hit.entityId);
    }
  } else {
    worldStore.selectedEntityId = 0;
  }
}

function findEntityAt(wx: number, wy: number): ClientEntity | null {
  let best: ClientEntity | null = null;
  let bestDist = 36;
  for (const ent of worldStore.entities.values()) {
    const d = Math.hypot(ent.renderX - wx, ent.renderY - wy);
    const radius = ent.isBoss ? 34 : 26;
    if (d <= radius && d < bestDist) {
      best = ent;
      bestDist = d;
    }
  }
  return best;
}

function resizeCanvas(): void {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const w = window.innerWidth;
  const h = window.innerHeight;
  canvas.width = Math.floor(w * dpr);
  canvas.height = Math.floor(h * dpr);
  canvas.style.width = `${w}px`;
  canvas.style.height = `${h}px`;
}

function updateInputAndCamera(nowMs: number, dtSec: number): void {
  let dx = 0;
  let dy = 0;
  if (keys.has('w') || keys.has('arrowup')) dy -= 1;
  if (keys.has('s') || keys.has('arrowdown')) dy += 1;
  if (keys.has('a') || keys.has('arrowleft')) dx -= 1;
  if (keys.has('d') || keys.has('arrowright')) dx += 1;
  if (dx !== 0 && dy !== 0) {
    const inv = 1 / Math.SQRT2;
    dx *= inv;
    dy *= inv;
  }

  const me = worldStore.me;
  if (me) {
    const facing = Math.atan2(mouseWorld.y - me.renderY, mouseWorld.x - me.renderX);
    const dirChanged = Math.abs(dx - lastSentDirX) > 0.01 || Math.abs(dy - lastSentDirY) > 0.01;
    if (dirChanged || ((dx !== 0 || dy !== 0) && nowMs - lastMoveSendMs >= 80)) {
      lastSentDirX = dx;
      lastSentDirY = dy;
      lastMoveSendMs = nowMs;
      worldStore.sendMove(dx, dy, facing);
    }
  }

  // 插值全部实体坐标
  const lerpAlpha = Math.min(1, dtSec * 15);
  for (const ent of worldStore.entities.values()) {
    const dist = Math.hypot(ent.x - ent.renderX, ent.y - ent.renderY);
    if (dist > 260) {
      ent.renderX = ent.x;
      ent.renderY = ent.y;
    } else {
      ent.renderX += (ent.x - ent.renderX) * lerpAlpha;
      ent.renderY += (ent.y - ent.renderY) * lerpAlpha;
    }
  }

  // 平滑预测投射物位置
  for (const p of worldStore.projectiles.values()) {
    p.x += p.vx * dtSec;
    p.y += p.vy * dtSec;
  }

  // 相机跟踪自身并限制在地图边界内
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const mapCfg = worldStore.currentMapConfig;
  const mapW = mapCfg?.width || 1600;
  const mapH = mapCfg?.height || 1000;
  if (me) {
    const targetCamX = me.renderX - vw / 2;
    const targetCamY = me.renderY - vh / 2;
    cam.x = Math.max(-80, Math.min(Math.max(-80, mapW - vw + 80), targetCamX));
    cam.y = Math.max(-80, Math.min(Math.max(-80, mapH - vh + 80), targetCamY));
    if (mapW < vw) cam.x = (mapW - vw) / 2;
    if (mapH < vh) cam.y = (mapH - vh) / 2;
  }
  mouseWorld.x = mouseScreen.x + cam.x;
  mouseWorld.y = mouseScreen.y + cam.y;

  // 检测附近传送阵
  let near: ParsedPortal | null = null;
  hoveredPortalId = 0;
  if (mapCfg && me) {
    const portals = parseMapPortals(mapCfg.portals);
    for (const p of portals) {
      if (Math.hypot(p.x - mouseWorld.x, p.y - mouseWorld.y) <= 58) {
        hoveredPortalId = p.id;
      }
      if (Math.hypot(p.x - me.renderX, p.y - me.renderY) <= 130) {
        near = p;
      }
    }
  }
  const nextNearId = near ? near.id : 0;
  if (nextNearId !== nearPortalId) {
    nearPortalId = nextNearId;
    emit('nearPortalChange', near);
  }
}

function getBiomePalette(mapId: number) {
  switch (mapId) {
    case 1002:
      return { bg: '#160d18', floor: '#1d1222', grid: 'rgba(244, 63, 94, 0.08)', border: '#f43f5e', wall: '#3b1d2e' };
    case 1003:
      return { bg: '#0b101b', floor: '#101726', grid: 'rgba(99, 102, 241, 0.09)', border: '#6366f1', wall: '#1e293b' };
    case 1004:
      return { bg: '#081519', floor: '#0d2026', grid: 'rgba(20, 184, 166, 0.09)', border: '#14b8a6', wall: '#164e63' };
    default:
      return { bg: '#0f172a', floor: '#162033', grid: 'rgba(56, 189, 248, 0.08)', border: '#38bdf8', wall: '#334155' };
  }
}

function getEntityColor(ent: ClientEntity): string {
  if (ent.entityType === 3) {
    return lubanTables.TbMonsterConfig.get(ent.monsterId)?.color || '#94a3b8';
  }
  return lubanTables.TbHeroConfig.get(ent.heroId)?.color || '#38bdf8';
}

function render(nowMs: number): void {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

  const mapCfg = worldStore.currentMapConfig;
  const mapW = mapCfg?.width || 1600;
  const mapH = mapCfg?.height || 1000;
  const pal = getBiomePalette(worldStore.mapId);

  // 1. 背景与世界坐标系平移
  ctx.fillStyle = pal.bg;
  ctx.fillRect(0, 0, vw, vh);

  ctx.save();
  ctx.translate(-cam.x, -cam.y);

  // 2. 地图地板与网格
  ctx.fillStyle = pal.floor;
  ctx.fillRect(0, 0, mapW, mapH);

  ctx.strokeStyle = pal.grid;
  ctx.lineWidth = 1;
  ctx.beginPath();
  for (let x = 0; x <= mapW; x += 80) {
    ctx.moveTo(x, 0);
    ctx.lineTo(x, mapH);
  }
  for (let y = 0; y <= mapH; y += 80) {
    ctx.moveTo(0, y);
    ctx.lineTo(mapW, y);
  }
  ctx.stroke();

  ctx.strokeStyle = pal.border;
  ctx.lineWidth = 3;
  ctx.strokeRect(0, 0, mapW, mapH);

  // 安全区标识（主城）
  if (!worldStore.allowPvp) {
    ctx.save();
    ctx.font = '700 18px system-ui';
    ctx.fillStyle = 'rgba(56, 189, 248, 0.22)';
    ctx.textAlign = 'center';
    ctx.fillText('安全区 · 圣光守护（可测试增益/变身，跨传送阵进入跨服竞技场或地牢）', mapW / 2, 46);
    ctx.restore();
  }

  // 3. 障碍墙
  const walls = parseMapWalls(mapCfg?.walls);
  for (const w of walls) {
    ctx.fillStyle = 'rgba(0,0,0,0.35)';
    ctx.fillRect(w.x + 6, w.y + 8, w.w, w.h);
    ctx.fillStyle = pal.wall;
    ctx.fillRect(w.x, w.y, w.w, w.h);
    ctx.strokeStyle = 'rgba(148, 163, 184, 0.35)';
    ctx.lineWidth = 2;
    ctx.strokeRect(w.x, w.y, w.w, w.h);
  }

  // 4. 传送阵
  const portals = parseMapPortals(mapCfg?.portals);
  const pulse = (Math.sin(nowMs / 320) + 1) * 0.5;
  for (const p of portals) {
    const targetCfg = lubanTables.TbMapConfig.get(p.targetMapId);
    const isCross = Boolean(targetCfg?.isCross);
    const mainColor = isCross ? '#f59e0b' : '#38bdf8';
    const isNear = nearPortalId === p.id;
    const isHover = hoveredPortalId === p.id;

    ctx.save();
    ctx.translate(p.x, p.y);
    const r = 46 + pulse * 6;
    const grad = ctx.createRadialGradient(0, 0, 8, 0, 0, r);
    grad.addColorStop(0, isCross ? 'rgba(251, 191, 36, 0.55)' : 'rgba(56, 189, 248, 0.55)');
    grad.addColorStop(1, 'rgba(15, 23, 42, 0)');
    ctx.fillStyle = grad;
    ctx.beginPath();
    ctx.arc(0, 0, r, 0, Math.PI * 2);
    ctx.fill();

    ctx.rotate(nowMs / 900);
    ctx.strokeStyle = mainColor;
    ctx.lineWidth = isNear || isHover ? 3.5 : 2;
    ctx.setLineDash([12, 8]);
    ctx.beginPath();
    ctx.arc(0, 0, 38, 0, Math.PI * 2);
    ctx.stroke();
    ctx.setLineDash([]);
    ctx.restore();

    ctx.save();
    ctx.textAlign = 'center';
    ctx.font = '700 13px system-ui';
    ctx.fillStyle = isCross ? '#fde68a' : '#bae6fd';
    ctx.fillText(isCross ? `✦ 跨服传送 · ${p.label}` : `❖ ${p.label}`, p.x, p.y - 52);
    if (isNear) {
      ctx.font = '600 12px system-ui';
      ctx.fillStyle = '#4ade80';
      ctx.fillText('[ 按 E 或点击传送 ]', p.x, p.y + 62);
    }
    ctx.restore();
  }

  // 5. 魔法场 / 陷阱载具
  for (const f of worldStore.magicFields.values()) {
    const isTrap = f.triggerMode === 'TRAP_ONCE';
    const isHeal = f.cueId.includes('heal') || f.cueId.includes('holy') || f.cueId.includes('sanctuary');
    const isIce = f.cueId.includes('blizzard') || f.cueId.includes('frost') || f.cueId.includes('ice');
    const isPoison = f.cueId.includes('poison') || f.cueId.includes('venom');
    const color = isHeal ? '#4ade80' : isIce ? '#38bdf8' : isPoison ? '#a855f7' : '#f97316';
    const flashing = f.flashUntilMs > nowMs;

    ctx.save();
    ctx.beginPath();
    ctx.arc(f.x, f.y, f.radius, 0, Math.PI * 2);
    ctx.fillStyle = flashing ? 'rgba(255,255,255,0.28)' : `${color}26`;
    ctx.fill();
    ctx.strokeStyle = color;
    ctx.lineWidth = flashing ? 3 : 2;
    if (isTrap && !f.armed) {
      ctx.setLineDash([6, 6]);
    }
    ctx.stroke();
    ctx.setLineDash([]);
    ctx.restore();
  }

  // 6. 施法预览指示器（对标老李 GAS TargetingPreview）
  drawTargetingPreview(ctx);

  // 7. 场景全部实体（玩家 / AI 英雄 / 野怪 / Boss）
  for (const ent of worldStore.entities.values()) {
    drawEntity(ctx, ent, nowMs);
  }

  // 8. 投射物载具
  for (const p of worldStore.projectiles.values()) {
    const color = p.cueId.includes('frost') || p.cueId.includes('ice')
      ? '#38bdf8'
      : p.cueId.includes('poison') || p.cueId.includes('shadow')
        ? '#c084fc'
        : p.cueId.includes('holy')
          ? '#fde047'
          : '#fb923c';
    ctx.save();
    ctx.beginPath();
    ctx.arc(p.x, p.y, Math.max(7, p.radius * 0.7), 0, Math.PI * 2);
    ctx.fillStyle = color;
    ctx.shadowColor = color;
    ctx.shadowBlur = 14;
    ctx.fill();
    ctx.strokeStyle = '#ffffff';
    ctx.lineWidth = 2;
    ctx.stroke();
    ctx.restore();
  }

  // 9. Cue 特效（挥砍/爆环/闪电链/冲锋轨迹）
  worldStore.cueVisuals = worldStore.cueVisuals.filter((c) => nowMs - c.startMs <= c.durationMs);
  for (const c of worldStore.cueVisuals) {
    const t = Math.min(1, (nowMs - c.startMs) / Math.max(1, c.durationMs));
    const alpha = 1 - t;
    ctx.save();
    ctx.globalAlpha = alpha;

    if (c.chainPoints && c.chainPoints.length >= 4) {
      ctx.strokeStyle = '#38bdf8';
      ctx.lineWidth = 4 * alpha + 1;
      ctx.shadowColor = '#38bdf8';
      ctx.shadowBlur = 12;
      ctx.beginPath();
      ctx.moveTo(c.chainPoints[0], c.chainPoints[1]);
      for (let i = 2; i < c.chainPoints.length; i += 2) {
        ctx.lineTo(c.chainPoints[i], c.chainPoints[i + 1]);
      }
      ctx.stroke();
    } else if (c.toX !== 0 || c.toY !== 0) {
      ctx.strokeStyle = c.cueId.includes('shadow') ? '#c084fc' : '#facc15';
      ctx.lineWidth = 6 * alpha + 2;
      ctx.beginPath();
      ctx.moveTo(c.x, c.y);
      ctx.lineTo(c.toX, c.toY);
      ctx.stroke();
    } else {
      const color = c.cueId.includes('boom') || c.cueId.includes('burn')
        ? '#f97316'
        : c.cueId.includes('heal') || c.cueId.includes('holy')
          ? '#4ade80'
          : c.cueId.includes('frost') || c.cueId.includes('ice')
            ? '#38bdf8'
            : c.cueId.includes('poison') || c.cueId.includes('shadow')
              ? '#a855f7'
              : c.cueId.includes('shield') || c.cueId.includes('gold')
                ? '#facc15'
                : '#fb7185';
      const r = Math.max(24, c.radius * (0.3 + t * 0.75));
      ctx.strokeStyle = color;
      ctx.fillStyle = `${color}30`;
      ctx.shadowColor = color;
      ctx.shadowBlur = 16;
      ctx.lineWidth = 4;
      ctx.beginPath();
      ctx.arc(c.x, c.y, r, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
      if (c.cueId.includes('boom') || c.cueId.includes('explosion') || c.cueId.includes('nova')) {
        ctx.strokeStyle = '#c084fc';
        ctx.lineWidth = 2.5;
        ctx.beginPath();
        ctx.arc(c.x, c.y, r * 0.65, 0, Math.PI * 2);
        ctx.stroke();
      }
      ctx.shadowBlur = 0;
    }
    ctx.restore();
  }

  // 10. 伤害/治疗/连携飘字
  worldStore.floatingTexts = worldStore.floatingTexts.filter((f) => nowMs - f.startMs <= f.durationMs);
  for (const f of worldStore.floatingTexts) {
    const t = Math.min(1, (nowMs - f.startMs) / f.durationMs);
    ctx.save();
    ctx.globalAlpha = 1 - t * t;
    ctx.textAlign = 'center';
    ctx.font = f.big ? '800 17px system-ui' : '700 14px system-ui';
    ctx.lineWidth = 3;
    ctx.strokeStyle = 'rgba(0,0,0,0.8)';
    const py = f.y - t * 44;
    ctx.strokeText(f.text, f.x, py);
    ctx.fillStyle = f.color;
    ctx.fillText(f.text, f.x, py);
    ctx.restore();
  }

  ctx.restore();
}

function drawTargetingPreview(ctx: CanvasRenderingContext2D): void {
  const abId = worldStore.previewAbilityId;
  const me = worldStore.me;
  if (!abId || !me) return;
  const abCfg = lubanTables.TbAbilityConfig.get(abId);
  if (!abCfg) return;

  const range = abCfg.castRange || 260;
  const radius = abCfg.aoeRadius || 120;
  const dx = mouseWorld.x - me.renderX;
  const dy = mouseWorld.y - me.renderY;
  const dist = Math.hypot(dx, dy);
  const angle = Math.atan2(dy, dx);
  const clampedDist = Math.min(dist, range);
  const cx = me.renderX + Math.cos(angle) * clampedDist;
  const cy = me.renderY + Math.sin(angle) * clampedDist;

  ctx.save();
  // 施法最大射程圈
  ctx.strokeStyle = 'rgba(56, 189, 248, 0.45)';
  ctx.lineWidth = 1.5;
  ctx.setLineDash([8, 6]);
  ctx.beginPath();
  ctx.arc(me.renderX, me.renderY, range, 0, Math.PI * 2);
  ctx.stroke();
  ctx.setLineDash([]);

  const mode = abCfg.previewType || 'CIRCLE';
  ctx.fillStyle = 'rgba(56, 189, 248, 0.22)';
  ctx.strokeStyle = '#38bdf8';
  ctx.lineWidth = 2;

  if (mode === 'SELF') {
    ctx.beginPath();
    ctx.arc(me.renderX, me.renderY, radius, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
  } else if (mode === 'SECTOR') {
    const halfRad = ((abCfg.aoeAngle || 90) * Math.PI) / 360;
    ctx.beginPath();
    ctx.moveTo(me.renderX, me.renderY);
    ctx.arc(me.renderX, me.renderY, Math.max(radius, range), angle - halfRad, angle + halfRad);
    ctx.closePath();
    ctx.fill();
    ctx.stroke();
  } else if (mode === 'LINE') {
    const w = abCfg.lineWidth || 44;
    ctx.translate(me.renderX, me.renderY);
    ctx.rotate(angle);
    ctx.fillRect(0, -w / 2, range, w);
    ctx.strokeRect(0, -w / 2, range, w);
  } else {
    // CIRCLE / CURSOR
    ctx.beginPath();
    ctx.arc(cx, cy, radius, 0, Math.PI * 2);
    ctx.fill();
    ctx.stroke();
  }
  ctx.restore();
}

function drawEntity(ctx: CanvasRenderingContext2D, ent: ClientEntity, nowMs: number): void {
  const isMe = ent.entityId === worldStore.meEntityId;
  const isSelected = ent.entityId === worldStore.selectedEntityId;
  const bodyR = ent.isBoss ? 28 : ent.entityType === 3 ? 19 : 21;
  const color = getEntityColor(ent);
  const isStunned = ent.tags.includes('state.stunned');
  const isSilenced = ent.tags.includes('state.silenced');
  const isRooted = ent.tags.includes('state.rooted');
  const isImmune = ent.tags.includes('state.invulnerable');
  const isSuperArmor = ent.tags.includes('state.super_armor');

  ctx.save();
  if (!ent.alive) {
    ctx.globalAlpha = 0.28;
  }

  // 选中高亮圈 / 自身光圈
  if (isSelected) {
    ctx.strokeStyle = '#facc15';
    ctx.lineWidth = 3;
    ctx.beginPath();
    ctx.arc(ent.renderX, ent.renderY, bodyR + 9, 0, Math.PI * 2);
    ctx.stroke();
  }
  if (isMe) {
    ctx.strokeStyle = 'rgba(56, 189, 248, 0.8)';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(ent.renderX, ent.renderY, bodyR + 5, 0, Math.PI * 2);
    ctx.stroke();
  }
  if (isImmune || isSuperArmor) {
    ctx.strokeStyle = isImmune ? '#fde047' : '#f97316';
    ctx.lineWidth = 3.5;
    ctx.shadowColor = isImmune ? '#fde047' : '#f97316';
    ctx.shadowBlur = 12;
    ctx.beginPath();
    ctx.arc(ent.renderX, ent.renderY, bodyR + 7, 0, Math.PI * 2);
    ctx.stroke();
    ctx.shadowBlur = 0;
  }

  // 实体主圆形与朝向箭头
  ctx.beginPath();
  ctx.arc(ent.renderX, ent.renderY, bodyR, 0, Math.PI * 2);
  ctx.fillStyle = color;
  ctx.fill();
  ctx.lineWidth = ent.isBoss ? 3.5 : 2;
  ctx.strokeStyle = ent.camp === 1 ? '#ef4444' : ent.camp === 2 ? '#3b82f6' : ent.isBoss ? '#facc15' : '#0f172a';
  ctx.stroke();

  // 朝向小三角
  const fx = ent.renderX + Math.cos(ent.facing) * (bodyR + 5);
  const fy = ent.renderY + Math.sin(ent.facing) * (bodyR + 5);
  ctx.beginPath();
  ctx.arc(fx, fy, 4, 0, Math.PI * 2);
  ctx.fillStyle = '#ffffff';
  ctx.fill();

  // 实体内心简称
  ctx.fillStyle = '#ffffff';
  ctx.font = '800 12px system-ui';
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  const badgeText = ent.isBoss ? 'BOSS' : ent.entityType === 3 ? '怪' : ent.entityType === 2 ? 'AI' : '我';
  ctx.fillText(isMe ? '我' : badgeText, ent.renderX, ent.renderY);

  // 控制状态特效标记
  if (isStunned) {
    ctx.fillStyle = '#facc15';
    ctx.font = '700 11px system-ui';
    ctx.fillText('💫 眩晕', ent.renderX, ent.renderY - bodyR - 36);
  } else if (isSilenced) {
    ctx.fillStyle = '#c084fc';
    ctx.font = '700 11px system-ui';
    ctx.fillText('🔇 沉默', ent.renderX, ent.renderY - bodyR - 36);
  } else if (isRooted) {
    ctx.fillStyle = '#38bdf8';
    ctx.font = '700 11px system-ui';
    ctx.fillText('⛓ 定身', ent.renderX, ent.renderY - bodyR - 36);
  }

  // 名称 + 等级
  ctx.textBaseline = 'alphabetic';
  ctx.font = '600 12px system-ui';
  ctx.fillStyle = isMe ? '#7dd3fc' : ent.isBoss ? '#fde047' : '#f1f5f9';
  const campTag = ent.camp === 1 ? '[红]' : ent.camp === 2 ? '[蓝]' : '';
  ctx.fillText(`${campTag}Lv.${ent.level} ${ent.name}`, ent.renderX, ent.renderY - bodyR - 20);

  // HP + Shield + MP 血条
  const barW = ent.isBoss ? 72 : 52;
  const barH = 6;
  const bx = ent.renderX - barW / 2;
  const by = ent.renderY - bodyR - 14;
  ctx.fillStyle = 'rgba(15, 23, 42, 0.85)';
  ctx.fillRect(bx - 1, by - 1, barW + 2, barH + 5);

  const hpRatio = Math.max(0, Math.min(1, ent.hp / Math.max(1, ent.hpMax)));
  ctx.fillStyle = isMe ? '#22c55e' : ent.entityType === 3 ? '#f97316' : '#ef4444';
  ctx.fillRect(bx, by, barW * hpRatio, barH);

  if (ent.shield > 0) {
    const shRatio = Math.max(0, Math.min(1, ent.shield / Math.max(1, ent.hpMax)));
    ctx.fillStyle = 'rgba(226, 232, 240, 0.9)';
    ctx.fillRect(bx, by, barW * shRatio, 2.5);
  }

  const mpRatio = Math.max(0, Math.min(1, ent.mp / Math.max(1, ent.mpMax)));
  ctx.fillStyle = '#38bdf8';
  ctx.fillRect(bx, by + barH + 1, barW * mpRatio, 2.5);

  // 底部最多展示 4 个激活 Status 徽章
  if (ent.statuses.length > 0 && ent.alive) {
    const shown = ent.statuses.slice(0, 4);
    const totalW = shown.length * 18 - 2;
    let sx = ent.renderX - totalW / 2;
    const sy = ent.renderY + bodyR + 8;
    for (const st of shown) {
      ctx.fillStyle = st.category === 'CONTROL' ? '#ef4444' : st.category === 'DEBUFF' || st.category === 'DOT' ? '#f97316' : '#22c55e';
      ctx.fillRect(sx, sy, 16, 14);
      ctx.fillStyle = '#ffffff';
      ctx.font = '700 9px system-ui';
      ctx.fillText(st.stacks > 1 ? String(st.stacks) : st.name.slice(0, 1), sx + 8, sy + 10);
      sx += 18;
    }
  }

  ctx.restore();
  void nowMs;
}

function loop(nowMs: number): void {
  const dtSec = lastFrameMs ? Math.min(0.05, (nowMs - lastFrameMs) / 1000) : 0.016;
  lastFrameMs = nowMs;
  updateInputAndCamera(nowMs, dtSec);
  render(nowMs);
  rafId = window.requestAnimationFrame(loop);
}

onMounted(() => {
  resizeCanvas();
  window.addEventListener('resize', resizeCanvas);
  window.addEventListener('keydown', onKeyDown);
  window.addEventListener('keyup', onKeyUp);
  window.addEventListener('blur', onBlur);
  rafId = window.requestAnimationFrame(loop);
});

onUnmounted(() => {
  window.cancelAnimationFrame(rafId);
  window.removeEventListener('resize', resizeCanvas);
  window.removeEventListener('keydown', onKeyDown);
  window.removeEventListener('keyup', onKeyUp);
  window.removeEventListener('blur', onBlur);
});
</script>

<template>
  <canvas
    ref="canvasRef"
    class="map-canvas"
    @mousemove="onMouseMove"
    @mousedown="onMouseDown"
    @contextmenu.prevent
  ></canvas>
</template>

<style scoped>
.map-canvas {
  display: block;
  position: fixed;
  inset: 0;
  width: 100vw;
  height: 100vh;
  cursor: crosshair;
  user-select: none;
}
</style>
