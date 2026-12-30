import { defineStore } from 'pinia';
import { simplegoactor } from '../proto/clientProto';
import { gameSocket } from '../net/gameSocket';
import { getErrorText } from '../net/errorText';
import { lubanTables } from '../config/lubanLoader';
import { useAuthStore } from './authStore';

const C = simplegoactor.client;
const MsgId = C.MsgId;

export interface ClientStatusInfo {
  statusId: number;
  code: string;
  name: string;
  category: string;
  stacks: number;
  remainMs: number;
  durationMs: number;
  sourceEntityId: number;
  syncedAtMs: number;
}

export interface ClientEntity {
  entityId: number;
  entityType: number;
  playerId: number;
  heroId: number;
  monsterId: number;
  name: string;
  level: number;
  camp: number;
  x: number;
  y: number;
  renderX: number;
  renderY: number;
  facing: number;
  moving: boolean;
  hp: number;
  hpMax: number;
  mp: number;
  mpMax: number;
  shield: number;
  shieldMax: number;
  moveSpeed: number;
  alive: boolean;
  respawnReadyMs: number;
  tags: string[];
  statuses: ClientStatusInfo[];
  isBoss: boolean;
}

export interface ClientProjectile {
  id: number;
  configId: number;
  ownerEntityId: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  radius: number;
  cueId: string;
}

export interface ClientMagicField {
  id: number;
  configId: number;
  ownerEntityId: number;
  camp: number;
  x: number;
  y: number;
  radius: number;
  triggerMode: string;
  armed: boolean;
  expireAtMs: number;
  durationMs: number;
  cueId: string;
  flashUntilMs: number;
}

export interface ClientCueVisual {
  id: number;
  cueId: string;
  sourceEntityId: number;
  targetEntityId: number;
  x: number;
  y: number;
  toX: number;
  toY: number;
  radius: number;
  angle: number;
  chainPoints: number[];
  startMs: number;
  durationMs: number;
}

export interface FloatingText {
  id: number;
  x: number;
  y: number;
  text: string;
  color: string;
  big: boolean;
  startMs: number;
  durationMs: number;
}

export interface AbilityRuntimeState {
  abilityId: number;
  slot: number;
  cdEndMs: number;
  cdTotalMs: number;
  charges: number;
  maxCharges: number;
  chargeRecoverEndMs: number;
  comboStage: number;
  comboExpireMs: number;
  toggleActive: boolean;
  isCasting: boolean;
}

export interface MapChatEntry {
  id: number;
  senderName: string;
  senderHeroId: number;
  content: string;
  sentAtMs: number;
}

export interface MapSummaryItem {
  mapId: number;
  mapKey: string;
  name: string;
  isPrivate: boolean;
  isCross: boolean;
  allowPvp: boolean;
  playerCount: number;
  aiCount: number;
  monsterCount: number;
}

let visualSeq = 1;

export const useWorldStore = defineStore('world', {
  state: () => ({
    mapId: 1001,
    mapKey: '',
    mapName: '圣光演武主城',
    isPrivate: false,
    isCross: false,
    nodeName: 'game1',
    allowPvp: false,
    meEntityId: 0,
    entities: new Map<number, ClientEntity>(),
    projectiles: new Map<number, ClientProjectile>(),
    magicFields: new Map<number, ClientMagicField>(),
    abilities: [] as AbilityRuntimeState[],
    cueVisuals: [] as ClientCueVisual[],
    floatingTexts: [] as FloatingText[],
    chats: [] as MapChatEntry[],

    // 英雄、属性点与天赋
    allocatedAttrs: { strength: 0, intelligence: 0, agility: 0, vitality: 0 },
    learnedTalents: [] as number[],
    activeAbilityIds: [] as number[],

    // 施法预览与智能施法（对标老李 GAS）
    smartCast: false,
    previewAbilityId: 0,
    selectedEntityId: 0,

    // GAS 实时调试抽屉
    debugOpen: false,
    debugTargetId: 0,
    debugSnap: null as simplegoactor.client.IGasDebugSnapshot | null,

    // 地图列表
    mapList: [] as MapSummaryItem[],
  }),

  getters: {
    me(state): ClientEntity | null {
      return state.entities.get(state.meEntityId) || null;
    },
    currentMapConfig(state) {
      return lubanTables.TbMapConfig.get(state.mapId);
    },
  },

  actions: {
    resetWorldState(): void {
      this.entities.clear();
      this.projectiles.clear();
      this.magicFields.clear();
      this.abilities = [];
      this.cueVisuals = [];
      this.floatingTexts = [];
      this.previewAbilityId = 0;
      this.selectedEntityId = 0;
      this.debugSnap = null;
      this.meEntityId = 0;
    },

    async enterMap(): Promise<void> {
      const reqBytes = C.MapEnterReq.encode(C.MapEnterReq.create({})).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_ENTER_REQ, MsgId.MAP_ENTER_RESP, reqBytes);
      const resp = C.MapEnterResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        throw new Error(getErrorText(resp.code));
      }
      this.resetWorldState();
      this.mapId = Number(resp.mapId || 1001);
      this.mapKey = resp.mapKey || '';
      this.mapName = resp.mapName || '未知地图';
      this.isPrivate = Boolean(resp.isPrivate);
      this.isCross = Boolean(resp.isCross);
      this.nodeName = resp.nodeName || 'game1';
      this.allowPvp = Boolean(resp.allowPvp);
      this.meEntityId = Number(resp.meEntityId || 0);

      for (const raw of resp.entities || []) {
        this.upsertEntity(raw);
      }
      for (const p of resp.projectiles || []) {
        this.upsertProjectile(p);
      }
      for (const f of resp.fields || []) {
        this.upsertField(f);
      }
      this.applyAbilityRuntimes(resp.abilities || []);

      // 如果调试面板处于打开状态，自动重新订阅自己
      if (this.debugOpen && this.meEntityId > 0) {
        void this.subscribeDebug(this.meEntityId);
      }
    },

    async changeMap(targetMapId: number, portalId = 0): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.MapChangeMapReq.encode(
        C.MapChangeMapReq.create({ targetMapId, portalId }),
      ).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_CHANGE_MAP_REQ, MsgId.MAP_CHANGE_MAP_RESP, reqBytes);
      const resp = C.MapChangeMapResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return;
      }
      if (resp.needTransfer && resp.targetWsUrl && resp.transferToken) {
        const label = resp.isCross ? '正在跨服传送至荣耀英雄竞技场...' : '正在跨服返回本服地图...';
        await authStore.transferToNode(resp.targetWsUrl, resp.transferToken, label);
        return;
      }
      // 同节点切图：服务端会自动推回新的 MAP_ENTER_RESP 或等待下一次同步；这里直接再刷一次确保同步
      await this.enterMap();
      authStore.showToast(`已传送至 ${this.mapName}`);
    },

    async createPrivateMap(title: string): Promise<string | null> {
      const authStore = useAuthStore();
      const reqBytes = C.MapCreatePrivateReq.encode(C.MapCreatePrivateReq.create({ title })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_CREATE_PRIVATE_REQ, MsgId.MAP_CREATE_PRIVATE_RESP, reqBytes);
      const resp = C.MapCreatePrivateResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return null;
      }
      await this.enterMap();
      authStore.showToast(`私人演武房 #${resp.roomCode} 创建成功！`);
      return resp.roomCode || null;
    },

    async joinPrivateMap(roomCode: string): Promise<boolean> {
      const authStore = useAuthStore();
      const reqBytes = C.MapJoinPrivateReq.encode(C.MapJoinPrivateReq.create({ roomCode: roomCode.trim() })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_JOIN_PRIVATE_REQ, MsgId.MAP_JOIN_PRIVATE_RESP, reqBytes);
      const resp = C.MapJoinPrivateResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return false;
      }
      // 若同节点直接刷新进入（跨节点将收到 MAP_SWITCH_PUSH 自动触发 transferToNode）
      await this.enterMap();
      return true;
    },

    async fetchMapList(): Promise<void> {
      const reqBytes = C.MapListReq.encode(C.MapListReq.create({})).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_LIST_REQ, MsgId.MAP_LIST_RESP, reqBytes);
      const resp = C.MapListResp.decode(respBytes);
      if (resp.code === C.ErrorCode.OK) {
        this.mapList = (resp.maps || []).map((m) => ({
          mapId: Number(m.mapId || 0),
          mapKey: m.mapKey || '',
          name: m.name || '',
          isPrivate: Boolean(m.isPrivate),
          isCross: Boolean(m.isCross),
          allowPvp: Boolean(m.allowPvp),
          playerCount: Number(m.playerCount || 0),
          aiCount: Number(m.aiCount || 0),
          monsterCount: Number(m.monsterCount || 0),
        }));
      }
    },

    sendMove(dirX: number, dirY: number, facing: number): void {
      const me = this.me;
      if (!me || !gameSocket.isConnected()) return;
      const reqBytes = C.MapMoveReq.encode(
        C.MapMoveReq.create({ x: me.x, y: me.y, dirX, dirY, facing }),
      ).finish();
      void gameSocket.request(MsgId.MAP_MOVE_REQ, MsgId.MAP_MOVE_RESP, reqBytes).catch(() => {});
    },

    async castAbility(abilityId: number, aimX: number, aimY: number, dirX: number, dirY: number, targetEntityId = 0): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.MapCastAbilityReq.encode(
        C.MapCastAbilityReq.create({ abilityId, targetEntityId, aimX, aimY, dirX, dirY }),
      ).finish();
      try {
        const respBytes = await gameSocket.request(MsgId.MAP_CAST_ABILITY_REQ, MsgId.MAP_CAST_ABILITY_RESP, reqBytes);
        const resp = C.MapCastAbilityResp.decode(respBytes);
        if (resp.runtime) {
          this.mergeAbilityRuntime(resp.runtime);
        }
        if (resp.code !== C.ErrorCode.OK) {
          authStore.showToast(getErrorText(resp.code), 1500);
        }
      } catch {
        // ignore transient error
      }
    },

    async cancelAbility(): Promise<void> {
      const reqBytes = C.MapCancelAbilityReq.encode(C.MapCancelAbilityReq.create({})).finish();
      await gameSocket.request(MsgId.MAP_CANCEL_ABILITY_REQ, MsgId.MAP_CANCEL_ABILITY_RESP, reqBytes).catch(() => {});
    },

    async respawn(backToCity = false): Promise<void> {
      if (backToCity) {
        await this.changeMap(lubanTables.TbGlobalConfig.birthMapId || 1001, 0);
        return;
      }
      const authStore = useAuthStore();
      const reqBytes = C.MapRespawnReq.encode(C.MapRespawnReq.create({ backToCity: false })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_RESPAWN_REQ, MsgId.MAP_RESPAWN_RESP, reqBytes);
      const resp = C.MapRespawnResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
      }
    },

    async spawnUnit(action: string, configId: number, camp = 0): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.MapSpawnUnitReq.encode(
        C.MapSpawnUnitReq.create({ action, configId, camp }),
      ).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_SPAWN_UNIT_REQ, MsgId.MAP_SPAWN_UNIT_RESP, reqBytes);
      const resp = C.MapSpawnUnitResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
      } else {
        authStore.showToast(action === 'clear_ai' ? `已清理 ${resp.affectedCnt} 名 AI 英雄` : '已执行场景单位召唤/刷新', 1600);
      }
    },

    async togglePvpCamp(camp: number): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.MapTogglePvpCampReq.encode(C.MapTogglePvpCampReq.create({ camp })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_TOGGLE_PVP_CAMP_REQ, MsgId.MAP_TOGGLE_PVP_CAMP_RESP, reqBytes);
      const resp = C.MapTogglePvpCampResp.decode(respBytes);
      if (resp.code === C.ErrorCode.OK) {
        const names = ['自由混战', '红队', '蓝队'];
        authStore.showToast(`已切换阵营：${names[resp.camp] || '自由混战'}`, 1600);
      }
    },

    async subscribeDebug(targetEntityId: number): Promise<void> {
      this.debugTargetId = targetEntityId;
      if (!gameSocket.isConnected()) return;
      const reqBytes = C.MapGasDebugSubReq.encode(C.MapGasDebugSubReq.create({ targetEntityId })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_GAS_DEBUG_SUB_REQ, MsgId.MAP_GAS_DEBUG_SUB_RESP, reqBytes);
      const resp = C.MapGasDebugSubResp.decode(respBytes);
      if (resp.code === C.ErrorCode.OK) {
        this.debugSnap = resp.snap || null;
      }
    },

    async sendChat(content: string): Promise<void> {
      const clean = content.trim();
      if (!clean) return;
      const reqBytes = C.MapChatReq.encode(C.MapChatReq.create({ content: clean })).finish();
      const respBytes = await gameSocket.request(MsgId.MAP_CHAT_REQ, MsgId.MAP_CHAT_RESP, reqBytes);
      const resp = C.MapChatResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        useAuthStore().showToast(getErrorText(resp.code));
      }
    },

    async fetchHeroProfile(): Promise<void> {
      const reqBytes = C.GetHeroProfileReq.encode(C.GetHeroProfileReq.create({})).finish();
      const respBytes = await gameSocket.request(MsgId.GET_HERO_PROFILE_REQ, MsgId.GET_HERO_PROFILE_RESP, reqBytes);
      const resp = C.GetHeroProfileResp.decode(respBytes);
      if (resp.code === C.ErrorCode.OK) {
        if (resp.brief) useAuthStore().applyBrief(resp.brief);
        if (resp.allocatedAttrs) {
          this.allocatedAttrs = {
            strength: Number(resp.allocatedAttrs.strength || 0),
            intelligence: Number(resp.allocatedAttrs.intelligence || 0),
            agility: Number(resp.allocatedAttrs.agility || 0),
            vitality: Number(resp.allocatedAttrs.vitality || 0),
          };
        }
        this.learnedTalents = (resp.learnedTalents || []).map(Number);
        this.activeAbilityIds = (resp.activeAbilities || []).map(Number);
      }
    },

    async switchHero(heroId: number): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.SwitchHeroReq.encode(C.SwitchHeroReq.create({ heroId })).finish();
      const respBytes = await gameSocket.request(MsgId.SWITCH_HERO_REQ, MsgId.SWITCH_HERO_RESP, reqBytes);
      const resp = C.SwitchHeroResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return;
      }
      if (resp.brief) authStore.applyBrief(resp.brief);
      this.learnedTalents = (resp.learnedTalents || []).map(Number);
      this.activeAbilityIds = (resp.activeAbilities || []).map(Number);
      this.previewAbilityId = 0;
      const heroCfg = lubanTables.TbHeroConfig.get(heroId);
      authStore.showToast(`已切换英雄：${heroCfg?.name || heroId}（6技能已就绪）`);
    },

    async allocateAttr(attrId: string, points = 1): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.AllocateAttrReq.encode(C.AllocateAttrReq.create({ attrId, points })).finish();
      const respBytes = await gameSocket.request(MsgId.ALLOCATE_ATTR_REQ, MsgId.ALLOCATE_ATTR_RESP, reqBytes);
      const resp = C.AllocateAttrResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return;
      }
      if (authStore.brief) authStore.brief.freeAttrPoints = Number(resp.freeAttrPoints || 0);
      if (resp.allocatedAttrs) {
        this.allocatedAttrs = {
          strength: Number(resp.allocatedAttrs.strength || 0),
          intelligence: Number(resp.allocatedAttrs.intelligence || 0),
          agility: Number(resp.allocatedAttrs.agility || 0),
          vitality: Number(resp.allocatedAttrs.vitality || 0),
        };
      }
    },

    async learnTalent(talentId: number): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.LearnTalentReq.encode(C.LearnTalentReq.create({ talentId })).finish();
      const respBytes = await gameSocket.request(MsgId.LEARN_TALENT_REQ, MsgId.LEARN_TALENT_RESP, reqBytes);
      const resp = C.LearnTalentResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        authStore.showToast(getErrorText(resp.code));
        return;
      }
      if (authStore.brief) authStore.brief.freeTalentPoints = Number(resp.freeTalentPoints || 0);
      this.learnedTalents = (resp.learnedTalents || []).map(Number);
      this.activeAbilityIds = (resp.activeAbilities || []).map(Number);
      const talCfg = lubanTables.TbTalentConfig.get(talentId);
      authStore.showToast(`已解锁天赋【${talCfg?.name || talentId}】！`);
    },

    async resetTalent(): Promise<void> {
      const authStore = useAuthStore();
      const reqBytes = C.ResetTalentReq.encode(C.ResetTalentReq.create({})).finish();
      const respBytes = await gameSocket.request(MsgId.RESET_TALENT_REQ, MsgId.RESET_TALENT_RESP, reqBytes);
      const resp = C.ResetTalentResp.decode(respBytes);
      if (resp.code === C.ErrorCode.OK) {
        if (authStore.brief) authStore.brief.freeTalentPoints = Number(resp.freeTalentPoints || 0);
        this.learnedTalents = [];
        this.activeAbilityIds = (resp.activeAbilities || []).map(Number);
        authStore.showToast('已重置当前英雄全部天赋点');
      }
    },

    // ==================== 下行推送分发 ====================

    handlePush(msgId: number, body: Uint8Array): void {
      const now = performance.now();
      switch (msgId) {
        case MsgId.MAP_ENTITY_CHANGE_PUSH: {
          const p = C.MapEntityChangePush.decode(body);
          for (const raw of p.addOrUpdate || []) {
            this.upsertEntity(raw);
          }
          for (const delId of p.removeEntityIds || []) {
            this.entities.delete(Number(delId));
          }
          break;
        }
        case MsgId.MAP_MOVE_PUSH: {
          const p = C.MapMovePush.decode(body);
          for (const mv of p.moves || []) {
            const ent = this.entities.get(Number(mv.entityId));
            if (ent) {
              ent.x = Number(mv.x || 0);
              ent.y = Number(mv.y || 0);
              ent.facing = Number(mv.facing || 0);
              ent.moving = Boolean(mv.moving);
            }
          }
          break;
        }
        case MsgId.MAP_ENTITY_STAT_PUSH: {
          const p = C.MapEntityStatPush.decode(body);
          for (const d of p.deltas || []) {
            const ent = this.entities.get(Number(d.entityId));
            if (ent) {
              ent.heroId = Number(d.heroId || ent.heroId);
              ent.level = Number(d.level || ent.level);
              ent.camp = Number(d.camp ?? ent.camp);
              ent.hp = Number(d.hp ?? ent.hp);
              ent.hpMax = Number(d.hpMax || ent.hpMax);
              ent.mp = Number(d.mp ?? ent.mp);
              ent.mpMax = Number(d.mpMax || ent.mpMax);
              ent.shield = Number(d.shield ?? 0);
              ent.shieldMax = Number(d.shieldMax ?? 0);
              ent.moveSpeed = Number(d.moveSpeed || ent.moveSpeed);
              ent.alive = Boolean(d.alive);
              ent.respawnReadyMs = Number(d.respawnReadyMs || 0);
            }
          }
          break;
        }
        case MsgId.MAP_ABILITY_STATE_PUSH: {
          const p = C.MapAbilityStatePush.decode(body);
          this.applyAbilityRuntimes(p.abilities || []);
          break;
        }
        case MsgId.MAP_STATUS_CHANGE_PUSH: {
          const p = C.MapStatusChangePush.decode(body);
          const ent = this.entities.get(Number(p.entityId));
          if (ent) {
            const syncedAtMs = Date.now();
            ent.statuses = (p.statuses || []).map((s) => ({
              statusId: Number(s.statusId || 0),
              code: s.code || '',
              name: s.name || '',
              category: s.category || 'BUFF',
              stacks: Number(s.stacks || 1),
              remainMs: Number(s.remainMs ?? -1),
              durationMs: Number(s.durationMs ?? 0),
              sourceEntityId: Number(s.sourceEntityId || 0),
              syncedAtMs,
            }));
          }
          break;
        }
        case MsgId.MAP_TAG_CHANGE_PUSH: {
          const p = C.MapTagChangePush.decode(body);
          const ent = this.entities.get(Number(p.entityId));
          if (ent) {
            ent.tags = [...(p.tags || [])];
          }
          break;
        }
        case MsgId.MAP_COMBAT_HIT_PUSH: {
          const p = C.MapCombatHitPush.decode(body);
          for (const h of p.hits || []) {
            const target = this.entities.get(Number(h.targetEntityId));
            if (!target) continue;
            let text = '';
            let color = '#f8fafc';
            let big = Boolean(h.isCrit);
            if (h.isImmune) {
              text = '免疫';
              color = '#fde047';
            } else if (h.isHeal) {
              text = h.label ? h.label : `+${h.value}`;
              color = '#4ade80';
            } else if (h.value && h.value > 0) {
              const prefix = h.isCrit ? '暴击 ' : h.isReflect ? '反伤 ' : '';
              text = `${prefix}-${h.value}`;
              if (h.absorbed && h.absorbed > 0) text += ` (盾${h.absorbed})`;
              if (h.damageType === 'TRUE') color = '#facc15';
              else if (h.damageType === 'MAGIC') color = '#38bdf8';
              else color = h.isCrit ? '#fb7185' : '#f87171';
            } else if (h.label) {
              text = h.label;
              color = '#f59e0b';
              big = true;
            }
            if (text) {
              this.floatingTexts.push({
                id: visualSeq++,
                x: target.renderX + (Math.random() - 0.5) * 28,
                y: target.renderY - 34,
                text,
                color,
                big,
                startMs: now,
                durationMs: big ? 1150 : 850,
              });
            }
            if (h.label && h.value && h.value > 0) {
              this.floatingTexts.push({
                id: visualSeq++,
                x: target.renderX,
                y: target.renderY - 54,
                text: h.label,
                color: '#fbbf24',
                big: true,
                startMs: now,
                durationMs: 1100,
              });
            }
          }
          break;
        }
        case MsgId.MAP_CUE_PUSH: {
          const p = C.MapCuePush.decode(body);
          for (const c of p.cues || []) {
            this.cueVisuals.push({
              id: visualSeq++,
              cueId: c.cueId || '',
              sourceEntityId: Number(c.sourceEntityId || 0),
              targetEntityId: Number(c.targetEntityId || 0),
              x: Number(c.x || 0),
              y: Number(c.y || 0),
              toX: Number(c.toX || 0),
              toY: Number(c.toY || 0),
              radius: Number(c.radius || 80),
              angle: Number(c.angle || 0),
              chainPoints: [...(c.chainPoints || [])],
              startMs: now,
              durationMs: Number(c.durationMs || 420),
            });
          }
          break;
        }
        case MsgId.MAP_PROJECTILE_PUSH: {
          const p = C.MapProjectilePush.decode(body);
          for (const s of p.spawned || []) this.upsertProjectile(s);
          for (const u of p.updated || []) this.upsertProjectile(u);
          for (const d of p.destroyedIds || []) this.projectiles.delete(Number(d));
          break;
        }
        case MsgId.MAP_MAGIC_FIELD_PUSH: {
          const p = C.MapMagicFieldPush.decode(body);
          for (const s of p.spawned || []) this.upsertField(s);
          for (const tid of p.triggeredIds || []) {
            const f = this.magicFields.get(Number(tid));
            if (f) f.flashUntilMs = now + 260;
          }
          for (const d of p.destroyedIds || []) this.magicFields.delete(Number(d));
          break;
        }
        case MsgId.MAP_SWITCH_PUSH: {
          const p = C.MapSwitchPush.decode(body);
          const authStore = useAuthStore();
          if (p.needTransfer && p.targetWsUrl && p.transferToken) {
            void authStore.transferToNode(p.targetWsUrl, p.transferToken, p.reason || '正在跨服传送...');
          } else {
            if (p.reason) authStore.showToast(p.reason);
            void this.enterMap();
          }
          break;
        }
        case MsgId.MAP_GAS_DEBUG_PUSH: {
          const p = C.MapGasDebugPush.decode(body);
          this.debugSnap = p.snap || null;
          break;
        }
        case MsgId.MAP_CHAT_PUSH: {
          const p = C.MapChatPush.decode(body);
          this.chats.push({
            id: visualSeq++,
            senderName: p.senderName || '',
            senderHeroId: Number(p.senderHeroId || 1),
            content: p.content || '',
            sentAtMs: Number(p.sentAtMs || Date.now()),
          });
          if (this.chats.length > 40) {
            this.chats.splice(0, this.chats.length - 40);
          }
          break;
        }
      }
    },

    upsertEntity(raw: simplegoactor.client.IMapEntityInfo): void {
      const id = Number(raw.entityId || 0);
      if (id <= 0) return;
      const existing = this.entities.get(id);
      const x = Number(raw.x || 0);
      const y = Number(raw.y || 0);
      const syncedAtMs = Date.now();
      const statuses: ClientStatusInfo[] = (raw.statuses || []).map((s) => ({
        statusId: Number(s.statusId || 0),
        code: s.code || '',
        name: s.name || '',
        category: s.category || 'BUFF',
        stacks: Number(s.stacks || 1),
        remainMs: Number(s.remainMs ?? -1),
        durationMs: Number(s.durationMs ?? 0),
        sourceEntityId: Number(s.sourceEntityId || 0),
        syncedAtMs,
      }));
      this.entities.set(id, {
        entityId: id,
        entityType: Number(raw.entityType || 1),
        playerId: Number(raw.playerId || 0),
        heroId: Number(raw.heroId || 0),
        monsterId: Number(raw.monsterId || 0),
        name: raw.name || '',
        level: Number(raw.level || 1),
        camp: Number(raw.camp || 0),
        x,
        y,
        renderX: existing ? existing.renderX : x,
        renderY: existing ? existing.renderY : y,
        facing: Number(raw.facing || 0),
        moving: existing ? existing.moving : false,
        hp: Number(raw.hp || 0),
        hpMax: Number(raw.hpMax || 100),
        mp: Number(raw.mp || 0),
        mpMax: Number(raw.mpMax || 100),
        shield: Number(raw.shield || 0),
        shieldMax: Number(raw.shieldMax || 0),
        moveSpeed: Number(raw.moveSpeed || 260),
        alive: Boolean(raw.alive),
        respawnReadyMs: Number(raw.respawnReadyMs || 0),
        tags: [...(raw.tags || [])],
        statuses,
        isBoss: Boolean(raw.isBoss),
      });
    },

    upsertProjectile(p: simplegoactor.client.IMapProjectileInfo): void {
      const id = Number(p.projectileInstanceId || 0);
      if (id <= 0) return;
      this.projectiles.set(id, {
        id,
        configId: Number(p.configId || 0),
        ownerEntityId: Number(p.ownerEntityId || 0),
        x: Number(p.x || 0),
        y: Number(p.y || 0),
        vx: Number(p.vx || 0),
        vy: Number(p.vy || 0),
        radius: Number(p.radius || 14),
        cueId: p.cueId || '',
      });
    },

    upsertField(f: simplegoactor.client.IMapMagicFieldInfo): void {
      const id = Number(f.fieldInstanceId || 0);
      if (id <= 0) return;
      this.magicFields.set(id, {
        id,
        configId: Number(f.configId || 0),
        ownerEntityId: Number(f.ownerEntityId || 0),
        camp: Number(f.camp || 0),
        x: Number(f.x || 0),
        y: Number(f.y || 0),
        radius: Number(f.radius || 120),
        triggerMode: f.triggerMode || 'PERIODIC',
        armed: Boolean(f.armed),
        expireAtMs: Number(f.expireAtMs || 0),
        durationMs: Number(f.durationMs || 5000),
        cueId: f.cueId || '',
        flashUntilMs: 0,
      });
    },

    applyAbilityRuntimes(list: simplegoactor.client.IAbilityRuntimeInfo[]): void {
      this.abilities = list.map((a) => ({
        abilityId: Number(a.abilityId || 0),
        slot: Number(a.slot || 0),
        cdEndMs: Number(a.cdEndMs || 0),
        cdTotalMs: Number(a.cdTotalMs || 0),
        charges: Number(a.charges || 0),
        maxCharges: Number(a.maxCharges || 1),
        chargeRecoverEndMs: Number(a.chargeRecoverEndMs || 0),
        comboStage: Number(a.comboStage || 0),
        comboExpireMs: Number(a.comboExpireMs || 0),
        toggleActive: Boolean(a.toggleActive),
        isCasting: Boolean(a.isCasting),
      }));
    },

    mergeAbilityRuntime(a: simplegoactor.client.IAbilityRuntimeInfo): void {
      const id = Number(a.abilityId || 0);
      const next: AbilityRuntimeState = {
        abilityId: id,
        slot: Number(a.slot || 0),
        cdEndMs: Number(a.cdEndMs || 0),
        cdTotalMs: Number(a.cdTotalMs || 0),
        charges: Number(a.charges || 0),
        maxCharges: Number(a.maxCharges || 1),
        chargeRecoverEndMs: Number(a.chargeRecoverEndMs || 0),
        comboStage: Number(a.comboStage || 0),
        comboExpireMs: Number(a.comboExpireMs || 0),
        toggleActive: Boolean(a.toggleActive),
        isCasting: Boolean(a.isCasting),
      };
      const idx = this.abilities.findIndex((x) => x.abilityId === id || x.slot === next.slot);
      if (idx >= 0) this.abilities[idx] = next;
      else this.abilities.push(next);
    },
  },
});
