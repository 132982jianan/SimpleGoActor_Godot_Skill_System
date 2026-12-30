<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useAuthStore } from '../stores/authStore';
import { useWorldStore, type AbilityRuntimeState } from '../stores/worldStore';
import { lubanTables, type ParsedPortal } from '../config/lubanLoader';
import MapCanvas from '../components/world/MapCanvas.vue';
import GasDebugDrawer from '../components/world/GasDebugDrawer.vue';

const authStore = useAuthStore();
const worldStore = useWorldStore();

const canvasComp = ref<InstanceType<typeof MapCanvas> | null>(null);
const nearPortal = ref<ParsedPortal | null>(null);

type ModalKind = 'none' | 'map' | 'hero' | 'arena';
const activeModal = ref<ModalKind>('none');
const privateTitle = ref('我的试炼演武场');
const joinRoomCode = ref('');
const chatInput = ref('');
const nowTick = ref(Date.now());

let tickTimer = 0;

const me = computed(() => worldStore.me);
const brief = computed(() => authStore.brief);
const allHeroes = computed(() => lubanTables.TbHeroConfig.getDataList());
const allMaps = computed(() => lubanTables.TbMapConfig.getDataList());
const allMonsters = computed(() => lubanTables.TbMonsterConfig.getDataList());

const currentHero = computed(() => {
  const hid = brief.value?.heroId || me.value?.heroId || 1;
  return lubanTables.TbHeroConfig.get(hid) || allHeroes.value[0];
});

const currentHeroTalents = computed(() => {
  const hid = currentHero.value?.id || 1;
  return lubanTables.TbTalentConfig.getDataList().filter((t) => t.heroId === hid);
});

const nextLevelExp = computed(() => {
  const lv = brief.value?.level || 1;
  return lubanTables.TbHeroLevelConfig.get(lv)?.expRequired || 99999;
});

const sortedAbilities = computed(() => {
  const runtimeMap = new Map<number, AbilityRuntimeState>();
  for (const rt of worldStore.abilities) {
    runtimeMap.set(rt.abilityId, rt);
  }
  const ids = worldStore.activeAbilityIds.length > 0
    ? worldStore.activeAbilityIds
    : (currentHero.value?.abilityIds || []);
  return ids.map((id, idx) => {
    const cfg = lubanTables.TbAbilityConfig.get(id);
    const rt = runtimeMap.get(id);
    return {
      slot: cfg?.slot || idx + 1,
      id,
      cfg,
      rt,
    };
  });
});

const respawnRemainSec = computed(() => {
  if (!me.value || me.value.alive) return 0;
  const serverNow = nowTick.value + authStore.serverTimeOffsetMs;
  return Math.max(0, Math.ceil((me.value.respawnReadyMs - serverNow) / 1000));
});

function getCdRemainSec(rt: AbilityRuntimeState | undefined): number {
  if (!rt || rt.cdEndMs <= 0) return 0;
  const serverNow = nowTick.value + authStore.serverTimeOffsetMs;
  return Math.max(0, (rt.cdEndMs - serverNow) / 1000);
}

function getCdPercent(rt: AbilityRuntimeState | undefined): number {
  if (!rt || rt.cdTotalMs <= 0 || rt.cdEndMs <= 0) return 0;
  const serverNow = nowTick.value + authStore.serverTimeOffsetMs;
  const rem = Math.max(0, rt.cdEndMs - serverNow);
  return Math.min(100, (rem / rt.cdTotalMs) * 100);
}

function triggerAbilitySlot(slotIndex: number): void {
  const item = sortedAbilities.value[slotIndex];
  if (!item || !item.cfg) return;
  if (item.cfg.archetype === 'PASSIVE') {
    authStore.showToast(`【${item.cfg.name}】为常驻被动技能，自动触发`, 1500);
    return;
  }

  const instantTypes = new Set(['TOGGLE', 'SELF', 'NONE']);
  const useSmart = worldStore.smartCast || item.cfg.smartCastDefault || instantTypes.has(item.cfg.previewType || '');

  if (useSmart) {
    worldStore.previewAbilityId = 0;
    const aim = canvasComp.value?.getAimState() || { aimX: 800, aimY: 500, dirX: 1, dirY: 0, targetEntityId: 0 };
    void worldStore.castAbility(item.id, aim.aimX, aim.aimY, aim.dirX, aim.dirY, aim.targetEntityId);
  } else {
    // 非智能施法：按第一次进入预览态，再按一次或左键确认施法
    if (worldStore.previewAbilityId === item.id) {
      worldStore.previewAbilityId = 0;
      const aim = canvasComp.value?.getAimState() || { aimX: 800, aimY: 500, dirX: 1, dirY: 0, targetEntityId: 0 };
      void worldStore.castAbility(item.id, aim.aimX, aim.aimY, aim.dirX, aim.dirY, aim.targetEntityId);
    } else {
      worldStore.previewAbilityId = item.id;
    }
  }
}

function onGlobalKeyDown(e: KeyboardEvent): void {
  if (e.target instanceof HTMLElement) {
    const tag = e.target.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || e.target.isContentEditable) return;
  }
  const key = e.key.toLowerCase();
  const slotByKey: Record<string, number> = {
    '1': 0, q: 0,
    '2': 1, r: 1,
    '3': 2, f: 2,
    '4': 3, c: 3,
    '5': 4, v: 4,
    '6': 5, x: 5,
  };
  if (key in slotByKey) {
    e.preventDefault();
    triggerAbilitySlot(slotByKey[key]);
  } else if (key === 'm') {
    void openModal('map');
  } else if (key === 'k') {
    void openModal('hero');
  } else if (key === 'g') {
    toggleDebug();
  }
}

async function openModal(kind: ModalKind): Promise<void> {
  if (activeModal.value === kind) {
    activeModal.value = 'none';
    return;
  }
  activeModal.value = kind;
  if (kind === 'map') {
    await worldStore.fetchMapList();
  } else if (kind === 'hero') {
    await worldStore.fetchHeroProfile();
  }
}

function toggleDebug(): void {
  worldStore.debugOpen = !worldStore.debugOpen;
  if (worldStore.debugOpen) {
    const target = worldStore.selectedEntityId || worldStore.meEntityId;
    void worldStore.subscribeDebug(target);
  } else {
    void worldStore.subscribeDebug(0);
  }
}

async function onTeleportMap(mapId: number): Promise<void> {
  activeModal.value = 'none';
  await worldStore.changeMap(mapId, 0);
}

async function onCreatePrivate(): Promise<void> {
  const code = await worldStore.createPrivateMap(privateTitle.value || '私人演武场');
  if (code) {
    activeModal.value = 'none';
  }
}

async function onJoinPrivate(): Promise<void> {
  if (!joinRoomCode.value.trim()) return;
  const ok = await worldStore.joinPrivateMap(joinRoomCode.value);
  if (ok) {
    joinRoomCode.value = '';
    activeModal.value = 'none';
  }
}

async function onSendChat(): Promise<void> {
  const text = chatInput.value.trim();
  if (!text) return;
  chatInput.value = '';
  await worldStore.sendChat(text);
}

function getHotKeyLabel(idx: number): string {
  const labels = ['1/Q', '2/R', '3/F', '4/C', '5/V', '6/X'];
  return labels[idx] || String(idx + 1);
}

function archetypeBadge(arch: string): string {
  const map: Record<string, string> = {
    ACTIVE: '主动',
    INSTANT: '瞬发',
    PROJECTILE: '弹道',
    MAGIC_FIELD: '法阵',
    CHARGE: '充能',
    COMBO: '连击',
    TOGGLE: '开关',
    SACRIFICE: '献祭',
    CHANNEL: '引导',
    PASSIVE: '被动',
  };
  return map[arch] || arch;
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKeyDown);
  tickTimer = window.setInterval(() => {
    nowTick.value = Date.now();
  }, 100);
});

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKeyDown);
  window.clearInterval(tickTimer);
});
</script>

<template>
  <div class="world-root">
    <!-- 1. 全屏 2D Canvas 场景渲染器 -->
    <MapCanvas ref="canvasComp" @near-portal-change="(p) => (nearPortal = p)" />

    <!-- 2. 顶部 MMO 导航 HUD -->
    <header class="top-hud">
      <div class="hud-left">
        <span class="node-badge" :class="{ cross: worldStore.isCross }">
          {{ worldStore.isCross ? `跨服 · ${worldStore.nodeName}` : `本服 · ${worldStore.nodeName}` }}
        </span>
        <div class="map-info">
          <span class="map-name">{{ worldStore.mapName }}</span>
          <span class="map-tag" :class="worldStore.allowPvp ? 'pvp' : 'safe'">
            {{ worldStore.isPrivate ? `私人房 #${worldStore.mapKey}` : worldStore.allowPvp ? 'PVP/PVE' : '安全区' }}
          </span>
        </div>
        <div v-if="brief" class="char-brief">
          <span class="hero-dot" :style="{ background: currentHero?.color || '#38bdf8' }"></span>
          <strong>{{ brief.nickname }}</strong>
          <span class="sub">Lv.{{ brief.level }} {{ currentHero?.name }}</span>
          <span class="sub">EXP {{ brief.exp }}/{{ nextLevelExp }}</span>
          <span class="sub kda">杀敌 {{ brief.pvpKills }} · 刷怪 {{ brief.monsterKills }}</span>
        </div>
      </div>

      <div class="hud-right">
        <button class="hud-btn" @click="openModal('map')">🗺 世界地图/跨服 (M)</button>
        <button class="hud-btn" @click="openModal('hero')">
          ⚔ 英雄/加点/天赋 (K)
          <span v-if="(brief?.freeAttrPoints || 0) + (brief?.freeTalentPoints || 0) > 0" class="red-dot">
            {{ (brief?.freeAttrPoints || 0) + (brief?.freeTalentPoints || 0) }}
          </span>
        </button>
        <button v-if="worldStore.allowPvp" class="hud-btn" @click="openModal('arena')">🤖 召唤AI/野怪/阵营</button>
        <button class="hud-btn" :class="{ active: worldStore.debugOpen }" @click="toggleDebug">
          🔬 GAS调试 (G)
        </button>
        <button class="hud-btn danger" @click="authStore.logout()">退出</button>
      </div>
    </header>

    <!-- 传送阵贴近快捷按钮 -->
    <div v-if="nearPortal" class="portal-banner">
      <span>已靠近传送阵：<strong>{{ nearPortal.label }}</strong></span>
      <button class="portal-go" @click="worldStore.changeMap(nearPortal.targetMapId, nearPortal.id)">
        立即传送 (E)
      </button>
    </div>

    <!-- 3. 右侧可折叠 GAS 实时调试面板 -->
    <GasDebugDrawer />

    <!-- 4. 左下角迷你地图聊天框 -->
    <section class="chat-panel">
      <div class="chat-list">
        <div v-for="c in worldStore.chats" :key="c.id" class="chat-line">
          <span class="chat-sender">[{{ c.senderName || '系统' }}]:</span>
          <span class="chat-text">{{ c.content }}</span>
        </div>
        <div v-if="worldStore.chats.length === 0" class="chat-empty">
          WASD 移动 · 鼠标瞄准 · 1~6 / QRF 放技能 · 点击单位可查看 GAS 调试面板
        </div>
      </div>
      <form class="chat-form" @submit.prevent="onSendChat">
        <input v-model="chatInput" maxlength="100" placeholder="地图频道聊天，回车发送..." />
        <button type="submit">发送</button>
      </form>
    </section>

    <!-- 5. 底部核心 GAS 6槽位技能动作条 + HP/MP/护盾状态 -->
    <footer class="bottom-bar">
      <div class="vitals-row" v-if="me">
        <div class="vital-track hp">
          <div class="vital-fill" :style="{ width: `${Math.min(100, (me.hp / Math.max(1, me.hpMax)) * 100)}%` }"></div>
          <div v-if="me.shield > 0" class="shield-fill" :style="{ width: `${Math.min(100, (me.shield / Math.max(1, me.hpMax)) * 100)}%` }"></div>
          <span class="vital-label">HP {{ me.hp }} / {{ me.hpMax }} <template v-if="me.shield > 0">(盾 {{ me.shield }})</template></span>
        </div>
        <div class="vital-track mp">
          <div class="vital-fill" :style="{ width: `${Math.min(100, (me.mp / Math.max(1, me.mpMax)) * 100)}%` }"></div>
          <span class="vital-label">MP {{ me.mp }} / {{ me.mpMax }}</span>
        </div>
        <label class="smart-toggle" title="关闭后按技能键显示范围预览，左键确认施法、右键取消">
          <input type="checkbox" v-model="worldStore.smartCast" />
          <span>智能施法</span>
        </label>
      </div>

      <div class="skills-row">
        <button
          v-for="(item, idx) in sortedAbilities"
          :key="item.id"
          class="skill-slot"
          :class="{
            previewing: worldStore.previewAbilityId === item.id,
            toggled: item.rt?.toggleActive,
            passive: item.cfg?.archetype === 'PASSIVE',
            cooling: getCdRemainSec(item.rt) > 0 && (item.rt?.charges ?? 1) <= 0,
          }"
          :title="`${item.cfg?.name || item.id}\n${item.cfg?.desc || ''}\n耗蓝:${item.cfg?.manaCost || 0} 冷却:${((item.cfg?.cooldownMs || 0) / 1000).toFixed(1)}s`"
          @click="triggerAbilitySlot(idx)"
        >
          <span class="hotkey">{{ getHotKeyLabel(idx) }}</span>
          <span class="arch-tag">{{ archetypeBadge(item.cfg?.archetype || '') }}</span>
          <div class="skill-name">{{ item.cfg?.name || `技能${item.id}` }}</div>
          <div class="skill-sub">
            <span v-if="item.cfg?.manaCost">蓝 {{ item.cfg.manaCost }}</span>
            <span v-else-if="item.cfg?.hpCost">血 {{ item.cfg.hpCost }}</span>
            <span v-else>{{ item.cfg?.archetype === 'PASSIVE' ? '被动' : '无消耗' }}</span>
          </div>

          <!-- 充能计数 -->
          <span v-if="(item.rt?.maxCharges || 1) > 1" class="charge-badge">
            {{ item.rt?.charges }}/{{ item.rt?.maxCharges }}
          </span>
          <!-- 连击段数 -->
          <span v-if="(item.rt?.comboStage || 0) > 0" class="combo-badge">
            第{{ (item.rt?.comboStage || 0) + 1 }}段
          </span>
          <!-- 冷却遮罩 -->
          <div v-if="getCdRemainSec(item.rt) > 0" class="cd-mask" :style="{ height: `${getCdPercent(item.rt)}%` }"></div>
          <span v-if="getCdRemainSec(item.rt) > 0" class="cd-text">{{ getCdRemainSec(item.rt).toFixed(1) }}</span>
        </button>
      </div>
    </footer>

    <!-- 6. 死亡复活遮罩弹窗 -->
    <div v-if="me && !me.alive" class="death-overlay">
      <div class="death-card">
        <h2>你已阵亡</h2>
        <p v-if="respawnRemainSec > 0">复活倒计时：<strong>{{ respawnRemainSec }}</strong> 秒</p>
        <p v-else>已准备就绪，请选择复活方式</p>
        <div class="death-actions">
          <button class="btn-primary" :disabled="respawnRemainSec > 0" @click="worldStore.respawn(false)">
            原地满血复活
          </button>
          <button class="btn-ghost" @click="worldStore.respawn(true)">
            回圣光主城复活
          </button>
        </div>
      </div>
    </div>

    <!-- 7. 模态弹窗：世界地图 & 跨服传送 / 私人房 -->
    <div v-if="activeModal === 'map'" class="modal-backdrop" @click.self="activeModal = 'none'">
      <div class="modal-card wide">
        <div class="modal-head">
          <h3>🗺 世界地图与跨服传送</h3>
          <button class="close-x" @click="activeModal = 'none'">✕</button>
        </div>
        <div class="map-grid">
          <div v-for="m in allMaps.filter((x) => x.mapType === 'PUBLIC')" :key="m.id" class="map-tile" :class="{ current: worldStore.mapId === m.id && !worldStore.isPrivate }">
            <div class="tile-top">
              <strong>{{ m.name }}</strong>
              <span class="badge" :class="m.isCross ? 'cross' : 'local'">
                {{ m.isCross ? '跨服 cross1' : '本服 game1' }}
              </span>
            </div>
            <p class="tile-desc">{{ m.desc }}</p>
            <div class="tile-foot">
              <span class="tile-meta">{{ m.allowPvp ? '允许PVP / 技能实战' : '安全主城' }}</span>
              <button class="btn-sm" :disabled="worldStore.mapId === m.id && !worldStore.isPrivate" @click="onTeleportMap(m.id)">
                {{ worldStore.mapId === m.id && !worldStore.isPrivate ? '当前所在' : m.isCross ? '跨服传送' : '传送前往' }}
              </button>
            </div>
          </div>
        </div>

        <div class="private-box">
          <h4>🏠 私人演武试炼房（6位房号独立 MapActor）</h4>
          <div class="private-row">
            <input v-model="privateTitle" maxlength="20" placeholder="输入房间标题" />
            <button class="btn-sm primary" @click="onCreatePrivate">创建私人演武房</button>
          </div>
          <div class="private-row">
            <input v-model="joinRoomCode" maxlength="6" placeholder="输入6位房号加入好友房间" />
            <button class="btn-sm" @click="onJoinPrivate">凭房号加入</button>
          </div>
        </div>

        <div v-if="worldStore.mapList.length > 0" class="active-maps">
          <h4>当前活跃地图与人数</h4>
          <div class="active-list">
            <div v-for="am in worldStore.mapList" :key="am.mapKey" class="active-item">
              <span>{{ am.name }} ({{ am.mapKey }}) {{ am.isCross ? '[跨服]' : '[本服]' }}</span>
              <span>玩家 {{ am.playerCount }} · AI {{ am.aiCount }} · 野怪 {{ am.monsterCount }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 8. 模态弹窗：英雄切换 / 自由属性加点 / 18 天赋树 -->
    <div v-if="activeModal === 'hero'" class="modal-backdrop" @click.self="activeModal = 'none'">
      <div class="modal-card wide">
        <div class="modal-head">
          <h3>⚔ 英雄职业切换 · 一级属性加点 · GAS 天赋修饰器</h3>
          <button class="close-x" @click="activeModal = 'none'">✕</button>
        </div>

        <div class="sec-label">切换出战英雄（6大英雄 · 36个Excel配置技能实时生效）</div>
        <div class="hero-strip">
          <button
            v-for="h in allHeroes"
            :key="h.id"
            class="hero-chip"
            :class="{ active: currentHero?.id === h.id }"
            :style="{ '--hc': h.color }"
            @click="worldStore.switchHero(h.id)"
          >
            <span class="dot" :style="{ background: h.color }"></span>
            <div>
              <div class="h-name">{{ h.name }}</div>
              <div class="h-title">{{ h.title }}</div>
            </div>
          </button>
        </div>

        <div class="growth-split">
          <div class="growth-col">
            <div class="sec-label">自由属性加点（剩余：<strong>{{ brief?.freeAttrPoints || 0 }}</strong> 点）</div>
            <div class="attr-alloc-list">
              <div class="alloc-row">
                <span>力量 Strength（物攻+护甲）</span>
                <strong>{{ worldStore.allocatedAttrs.strength }}</strong>
                <button class="btn-xs" :disabled="(brief?.freeAttrPoints || 0) <= 0" @click="worldStore.allocateAttr('strength', 1)">+1</button>
              </div>
              <div class="alloc-row">
                <span>智力 Intelligence（法强+法力）</span>
                <strong>{{ worldStore.allocatedAttrs.intelligence }}</strong>
                <button class="btn-xs" :disabled="(brief?.freeAttrPoints || 0) <= 0" @click="worldStore.allocateAttr('intelligence', 1)">+1</button>
              </div>
              <div class="alloc-row">
                <span>敏捷 Agility（暴击+移速）</span>
                <strong>{{ worldStore.allocatedAttrs.agility }}</strong>
                <button class="btn-xs" :disabled="(brief?.freeAttrPoints || 0) <= 0" @click="worldStore.allocateAttr('agility', 1)">+1</button>
              </div>
              <div class="alloc-row">
                <span>耐力 Vitality（最大生命+回血）</span>
                <strong>{{ worldStore.allocatedAttrs.vitality }}</strong>
                <button class="btn-xs" :disabled="(brief?.freeAttrPoints || 0) <= 0" @click="worldStore.allocateAttr('vitality', 1)">+1</button>
              </div>
            </div>
          </div>

          <div class="growth-col">
            <div class="sec-label talent-head">
              <span>{{ currentHero?.name }} 天赋树（剩余：<strong>{{ brief?.freeTalentPoints || 0 }}</strong> 点）</span>
              <button class="btn-xs danger" @click="worldStore.resetTalent()">重置天赋</button>
            </div>
            <div class="talent-list">
              <div
                v-for="t in currentHeroTalents"
                :key="t.id"
                class="talent-card"
                :class="{ learned: worldStore.learnedTalents.includes(t.id) }"
              >
                <div class="tal-top">
                  <strong>{{ t.name }}</strong>
                  <span class="tal-type">{{ t.modifierType }}</span>
                </div>
                <p>{{ t.desc }}</p>
                <button
                  class="btn-xs"
                  :disabled="worldStore.learnedTalents.includes(t.id) || (brief?.freeTalentPoints || 0) < t.costPoints"
                  @click="worldStore.learnTalent(t.id)"
                >
                  {{ worldStore.learnedTalents.includes(t.id) ? '已解锁' : `学习 (${t.costPoints}点)` }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 9. 模态弹窗：竞技场召唤 AI / 野怪 / 阵营控制 -->
    <div v-if="activeModal === 'arena'" class="modal-backdrop" @click.self="activeModal = 'none'">
      <div class="modal-card">
        <div class="modal-head">
          <h3>🤖 场景实测工具（AI 英雄 / 野怪 / 阵营）</h3>
          <button class="close-x" @click="activeModal = 'none'">✕</button>
        </div>

        <div class="sec-label">切换我的 PVP 阵营</div>
        <div class="btn-row">
          <button class="btn-sm" @click="worldStore.togglePvpCamp(0)">自由混战</button>
          <button class="btn-sm red" @click="worldStore.togglePvpCamp(1)">加入红队</button>
          <button class="btn-sm blue" @click="worldStore.togglePvpCamp(2)">加入蓝队</button>
        </div>

        <div class="sec-label">召唤 AI 陪练英雄（自动走位与放 6 技能）</div>
        <div class="btn-row wrap">
          <button v-for="h in allHeroes" :key="h.id" class="btn-sm" @click="worldStore.spawnUnit('spawn_ai_hero', h.id, 0)">
            + {{ h.name }} AI
          </button>
          <button class="btn-sm danger" @click="worldStore.spawnUnit('clear_ai', 0, 0)">清空本图 AI</button>
        </div>

        <div class="sec-label">召唤野怪 / 精英首领</div>
        <div class="btn-row wrap">
          <button v-for="m in allMonsters" :key="m.id" class="btn-sm" @click="worldStore.spawnUnit('spawn_monster', m.id, 99)">
            + {{ m.name }} (Lv.{{ m.level }})
          </button>
          <button class="btn-sm" @click="worldStore.spawnUnit('reset_monsters', 0, 99)">重置刷怪点</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.world-root {
  position: fixed;
  inset: 0;
  overflow: hidden;
  color: #f8fafc;
  font-family: system-ui, -apple-system, 'Segoe UI', sans-serif;
}
.top-hud {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: 48px;
  padding: 0 12px;
  background: rgba(11, 18, 32, 0.86);
  border-bottom: 1px solid rgba(148, 163, 184, 0.18);
  backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  z-index: 20;
}
.hud-left,
.hud-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.node-badge {
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  background: rgba(56, 189, 248, 0.18);
  border: 1px solid #38bdf8;
  color: #7dd3fc;
}
.node-badge.cross {
  background: rgba(245, 158, 11, 0.2);
  border-color: #f59e0b;
  color: #fde68a;
}
.map-info {
  display: flex;
  align-items: center;
  gap: 6px;
}
.map-name {
  font-weight: 700;
  font-size: 14px;
}
.map-tag {
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
}
.map-tag.safe {
  background: rgba(34, 197, 94, 0.18);
  color: #86efac;
}
.map-tag.pvp {
  background: rgba(239, 68, 68, 0.2);
  color: #fca5a5;
}
.char-brief {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: 10px;
  padding-left: 10px;
  border-left: 1px solid rgba(148, 163, 184, 0.2);
  font-size: 12px;
}
.hero-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}
.sub {
  color: #94a3b8;
}
.kda {
  color: #fbbf24;
}
.hud-btn {
  position: relative;
  padding: 6px 10px;
  border-radius: 8px;
  border: 1px solid rgba(148, 163, 184, 0.25);
  background: rgba(30, 41, 59, 0.85);
  color: #e2e8f0;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.hud-btn:hover,
.hud-btn.active {
  border-color: #38bdf8;
  background: rgba(56, 189, 248, 0.2);
}
.hud-btn.danger {
  border-color: rgba(239, 68, 68, 0.4);
  color: #fca5a5;
}
.red-dot {
  margin-left: 4px;
  padding: 0 5px;
  border-radius: 999px;
  background: #ef4444;
  color: #fff;
  font-size: 10px;
}
.portal-banner {
  position: fixed;
  top: 58px;
  left: 50%;
  transform: translateX(-50%);
  padding: 8px 16px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.92);
  border: 1px solid #f59e0b;
  display: flex;
  align-items: center;
  gap: 12px;
  z-index: 25;
  font-size: 13px;
}
.portal-go {
  padding: 4px 12px;
  border-radius: 999px;
  border: none;
  background: linear-gradient(135deg, #f59e0b, #ea580c);
  color: #fff;
  font-weight: 700;
  cursor: pointer;
}
.chat-panel {
  position: fixed;
  left: 12px;
  bottom: 12px;
  width: 320px;
  background: rgba(11, 18, 32, 0.82);
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 10px;
  padding: 8px;
  z-index: 20;
  backdrop-filter: blur(6px);
}
.chat-list {
  height: 92px;
  overflow-y: auto;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  gap: 3px;
  margin-bottom: 6px;
}
.chat-sender {
  color: #38bdf8;
  font-weight: 600;
  margin-right: 4px;
}
.chat-empty {
  color: #94a3b8;
  line-height: 1.5;
}
.chat-form {
  display: flex;
  gap: 6px;
}
.chat-form input {
  flex: 1;
  padding: 5px 8px;
  border-radius: 6px;
  border: 1px solid rgba(148, 163, 184, 0.25);
  background: rgba(15, 23, 42, 0.85);
  color: #f8fafc;
  font-size: 12px;
}
.chat-form button {
  padding: 5px 10px;
  border-radius: 6px;
  border: none;
  background: #0284c7;
  color: #fff;
  cursor: pointer;
  font-size: 12px;
}
.bottom-bar {
  position: fixed;
  left: 50%;
  bottom: 12px;
  transform: translateX(-50%);
  padding: 8px 12px;
  background: rgba(11, 18, 32, 0.9);
  border: 1px solid rgba(148, 163, 184, 0.25);
  border-radius: 14px;
  backdrop-filter: blur(8px);
  z-index: 22;
  display: flex;
  flex-direction: column;
  gap: 8px;
  box-shadow: 0 10px 28px rgba(0, 0, 0, 0.5);
}
.vitals-row {
  display: flex;
  align-items: center;
  gap: 10px;
}
.vital-track {
  position: relative;
  flex: 1;
  height: 18px;
  border-radius: 999px;
  background: rgba(30, 41, 59, 0.95);
  overflow: hidden;
  border: 1px solid rgba(148, 163, 184, 0.2);
}
.vital-fill {
  height: 100%;
  transition: width 0.12s linear;
}
.vital-track.hp .vital-fill {
  background: linear-gradient(90deg, #16a34a, #22c55e);
}
.vital-track.mp .vital-fill {
  background: linear-gradient(90deg, #0284c7, #38bdf8);
}
.shield-fill {
  position: absolute;
  top: 0;
  left: 0;
  height: 4px;
  background: #f8fafc;
}
.vital-label {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 700;
  text-shadow: 0 1px 2px #000;
}
.smart-toggle {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #cbd5e1;
  cursor: pointer;
  white-space: nowrap;
}
.skills-row {
  display: flex;
  gap: 8px;
}
.skill-slot {
  position: relative;
  width: 96px;
  height: 68px;
  border-radius: 10px;
  border: 1.5px solid rgba(148, 163, 184, 0.3);
  background: linear-gradient(180deg, rgba(30, 41, 59, 0.95), rgba(15, 23, 42, 0.95));
  color: #f8fafc;
  cursor: pointer;
  padding: 6px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  overflow: hidden;
  text-align: left;
}
.skill-slot:hover {
  border-color: #38bdf8;
}
.skill-slot.previewing {
  border-color: #facc15;
  box-shadow: 0 0 14px rgba(250, 204, 21, 0.55);
}
.skill-slot.toggled {
  border-color: #4ade80;
  box-shadow: 0 0 14px rgba(74, 222, 128, 0.55);
}
.skill-slot.passive {
  border-style: dashed;
  opacity: 0.9;
}
.hotkey {
  font-size: 10px;
  font-weight: 700;
  color: #94a3b8;
}
.arch-tag {
  position: absolute;
  top: 5px;
  right: 6px;
  font-size: 9px;
  padding: 1px 4px;
  border-radius: 4px;
  background: rgba(56, 189, 248, 0.2);
  color: #7dd3fc;
}
.skill-name {
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.skill-sub {
  font-size: 10px;
  color: #94a3b8;
}
.charge-badge,
.combo-badge {
  position: absolute;
  bottom: 4px;
  right: 5px;
  font-size: 10px;
  font-weight: 800;
  padding: 0 4px;
  border-radius: 4px;
  background: #f59e0b;
  color: #0f172a;
}
.combo-badge {
  background: #ec4899;
  color: #fff;
}
.cd-mask {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(2, 6, 23, 0.72);
  pointer-events: none;
}
.cd-text {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 800;
  color: #fde047;
  text-shadow: 0 2px 4px #000;
  pointer-events: none;
}
.death-overlay,
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(2, 6, 23, 0.68);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 50;
}
.death-card,
.modal-card {
  background: #0f172a;
  border: 1px solid rgba(56, 189, 248, 0.35);
  border-radius: 14px;
  padding: 18px 20px;
  width: 560px;
  max-width: 94vw;
  max-height: 86vh;
  overflow-y: auto;
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.65);
}
.modal-card.wide {
  width: 780px;
}
.death-card {
  width: 360px;
  text-align: center;
}
.death-actions {
  margin-top: 16px;
  display: flex;
  gap: 10px;
  justify-content: center;
}
.modal-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.modal-head h3 {
  margin: 0;
  font-size: 16px;
}
.close-x {
  background: transparent;
  border: none;
  color: #94a3b8;
  font-size: 18px;
  cursor: pointer;
}
.map-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 10px;
}
.map-tile {
  padding: 12px;
  border-radius: 10px;
  background: rgba(30, 41, 59, 0.72);
  border: 1px solid rgba(148, 163, 184, 0.2);
}
.map-tile.current {
  border-color: #38bdf8;
}
.tile-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.badge {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 999px;
}
.badge.local {
  background: rgba(56, 189, 248, 0.2);
  color: #7dd3fc;
}
.badge.cross {
  background: rgba(245, 158, 11, 0.22);
  color: #fde68a;
}
.tile-desc {
  margin: 8px 0;
  font-size: 12px;
  color: #94a3b8;
  min-height: 32px;
}
.tile-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.tile-meta {
  font-size: 11px;
  color: #cbd5e1;
}
.private-box,
.active-maps {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid rgba(148, 163, 184, 0.16);
}
.private-box h4,
.active-maps h4 {
  margin: 0 0 8px;
  font-size: 13px;
}
.private-row {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}
.private-row input {
  flex: 1;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid rgba(148, 163, 184, 0.25);
  background: #1e293b;
  color: #f8fafc;
}
.active-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
}
.active-item {
  display: flex;
  justify-content: space-between;
  padding: 6px 10px;
  border-radius: 6px;
  background: rgba(30, 41, 59, 0.65);
}
.sec-label {
  font-size: 12px;
  font-weight: 700;
  color: #94a3b8;
  margin: 10px 0 8px;
}
.hero-strip {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}
.hero-chip {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  border: 1px solid rgba(148, 163, 184, 0.22);
  background: rgba(30, 41, 59, 0.7);
  color: #f8fafc;
  cursor: pointer;
  text-align: left;
}
.hero-chip.active {
  border-color: var(--hc);
  background: rgba(56, 189, 248, 0.16);
}
.hero-chip .dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  flex-shrink: 0;
}
.h-name {
  font-weight: 700;
  font-size: 13px;
}
.h-title {
  font-size: 11px;
  color: #94a3b8;
}
.growth-split {
  display: grid;
  grid-template-columns: 1fr 1.2fr;
  gap: 14px;
  margin-top: 10px;
}
.attr-alloc-list,
.talent-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.alloc-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 8px;
  background: rgba(30, 41, 59, 0.72);
  font-size: 12px;
}
.talent-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.talent-card {
  padding: 9px 10px;
  border-radius: 8px;
  background: rgba(30, 41, 59, 0.72);
  border: 1px solid rgba(148, 163, 184, 0.2);
}
.talent-card.learned {
  border-color: #22c55e;
  background: rgba(22, 163, 74, 0.14);
}
.tal-top {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
}
.tal-type {
  font-size: 10px;
  color: #38bdf8;
}
.talent-card p {
  margin: 5px 0 8px;
  font-size: 11.5px;
  color: #cbd5e1;
}
.btn-row {
  display: flex;
  gap: 8px;
}
.btn-row.wrap {
  flex-wrap: wrap;
}
.btn-primary,
.btn-ghost,
.btn-sm,
.btn-xs {
  border-radius: 8px;
  border: 1px solid rgba(148, 163, 184, 0.3);
  background: rgba(30, 41, 59, 0.9);
  color: #f8fafc;
  cursor: pointer;
  font-weight: 600;
}
.btn-primary,
.btn-sm.primary {
  background: linear-gradient(135deg, #0284c7, #2563eb);
  border-color: #38bdf8;
}
.btn-primary,
.btn-ghost {
  padding: 9px 16px;
}
.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
}
.btn-sm.red {
  border-color: #ef4444;
  color: #fca5a5;
}
.btn-sm.blue {
  border-color: #3b82f6;
  color: #93c5fd;
}
.btn-sm.danger,
.btn-xs.danger {
  border-color: rgba(239, 68, 68, 0.45);
  color: #fca5a5;
}
.btn-xs {
  padding: 4px 10px;
  font-size: 11px;
}
button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
</style>
