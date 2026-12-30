import { defineStore } from 'pinia';
import { simplegoactor } from '../proto/clientProto';
import { gameSocket } from '../net/gameSocket';
import { fetchPortalBulletins, portalLogin, type BulletinEntry } from '../net/portalApi';
import { getErrorText } from '../net/errorText';
import { useWorldStore } from './worldStore';

const C = simplegoactor.client;
const MsgId = C.MsgId;

export type AppView = 'login' | 'createRole' | 'world';

export interface PlayerBriefState {
  playerId: number;
  loginType: number;
  loginName: string;
  nickname: string;
  heroId: number;
  level: number;
  exp: number;
  freeAttrPoints: number;
  freeTalentPoints: number;
  currentMapId: number;
  currentMapKey: string;
  pvpKills: number;
  pvpDeaths: number;
  monsterKills: number;
  clientIp: string;
}

const STORAGE_LAST_ACCOUNT = 'mmo_gas_last_account';

export const useAuthStore = defineStore('auth', {
  state: () => ({
    view: 'login' as AppView,
    loading: false,
    transferring: false,
    lastAccount: localStorage.getItem(STORAGE_LAST_ACCOUNT) || '',
    loginType: 1 as 1 | 2,
    loginName: '',
    token: '',
    gameWsUrl: '',
    gameNodeId: 0,
    brief: null as PlayerBriefState | null,
    bulletins: [] as BulletinEntry[],
    serverTimeOffsetMs: 0,
    toastText: '',
    toastTimer: 0 as number,
    kickedMessage: '',
    disconnectedReason: '',
    socketListenersBound: false,
  }),

  getters: {
    loginBulletins(state): BulletinEntry[] {
      return state.bulletins.filter((b) => b.type === 1);
    },
  },

  actions: {
    nowServerMs(): number {
      return Date.now() + this.serverTimeOffsetMs;
    },

    showToast(text: string, durationMs = 2600): void {
      if (!text) return;
      this.toastText = text;
      if (this.toastTimer) {
        window.clearTimeout(this.toastTimer);
      }
      this.toastTimer = window.setTimeout(() => {
        this.toastText = '';
        this.toastTimer = 0;
      }, durationMs);
    },

    async loadBulletins(): Promise<void> {
      this.bulletins = await fetchPortalBulletins();
    },

    bindSocketListeners(): void {
      if (this.socketListenersBound) return;
      this.socketListenersBound = true;

      gameSocket.onServerTime((serverTimeMs) => {
        this.serverTimeOffsetMs = serverTimeMs - Date.now();
      });

      gameSocket.onDisconnect((reason) => {
        if (this.transferring) {
          return;
        }
        if (this.view !== 'login' && !this.kickedMessage) {
          this.disconnectedReason = reason;
          this.showToast(`网络连接断开：${reason}`);
        }
      });

      gameSocket.onPush((msgId, body) => {
        if (msgId === MsgId.PLAYER_INFO_PUSH) {
          const push = C.PlayerInfoPush.decode(body);
          if (push.brief) {
            this.applyBrief(push.brief);
          }
          if (push.serverTimeMs) {
            this.serverTimeOffsetMs = Number(push.serverTimeMs) - Date.now();
          }
          return;
        }
        if (msgId === MsgId.CLOCK_SYNC_PUSH) {
          const push = C.ClockSyncPush.decode(body);
          if (push.serverTimeMs) {
            this.serverTimeOffsetMs = Number(push.serverTimeMs) - Date.now();
          }
          return;
        }
        if (msgId === MsgId.ACCOUNT_KICKED_PUSH) {
          const push = C.AccountKickedPush.decode(body);
          this.kickedMessage = push.message || '账号已被断开连接，请重新登录';
          gameSocket.disconnect('kicked');
          this.view = 'login';
          useWorldStore().resetWorldState();
          return;
        }
        useWorldStore().handlePush(msgId, body);
      });
    },

    applyBrief(raw: simplegoactor.client.IPlayerBrief): void {
      this.brief = {
        playerId: Number(raw.playerId || 0),
        loginType: Number(raw.loginType || 1),
        loginName: raw.loginName || this.loginName,
        nickname: raw.nickname || '',
        heroId: Number(raw.heroId || 1),
        level: Number(raw.level || 1),
        exp: Number(raw.exp || 0),
        freeAttrPoints: Number(raw.freeAttrPoints || 0),
        freeTalentPoints: Number(raw.freeTalentPoints || 0),
        currentMapId: Number(raw.currentMapId || 1001),
        currentMapKey: raw.currentMapKey || '',
        pvpKills: Number(raw.pvpKills || 0),
        pvpDeaths: Number(raw.pvpDeaths || 0),
        monsterKills: Number(raw.monsterKills || 0),
        clientIp: raw.clientIp || '',
      };
    },

    async loginWithDebug(rawAccount: string): Promise<void> {
      const account = rawAccount.trim();
      if (!account) {
        throw new Error('请输入登录账号');
      }
      await this.executeLogin(1, { loginType: 1, loginName: account });
      localStorage.setItem(STORAGE_LAST_ACCOUNT, account);
      this.lastAccount = account;
    },

    async executeLogin(
      loginType: 1 | 2,
      payload: { loginType: 1 | 2; loginName?: string; wxCode?: string },
    ): Promise<void> {
      this.loading = true;
      this.kickedMessage = '';
      this.disconnectedReason = '';
      try {
        this.bindSocketListeners();
        const portalRes = await portalLogin(payload);
        this.loginType = loginType;
        this.loginName = portalRes.loginName;
        this.token = portalRes.token;
        this.gameWsUrl = portalRes.gameWsUrl;
        this.gameNodeId = portalRes.gameNodeId;

        await gameSocket.connectUrl(portalRes.gameWsUrl);
        await this.authenticateCurrentSocket(portalRes.loginName, portalRes.token);
      } finally {
        this.loading = false;
      }
    },

    async authenticateCurrentSocket(loginName: string, token: string): Promise<void> {
      const reqBytes = C.PlayerLoginReq.encode(
        C.PlayerLoginReq.create({
          loginType: this.loginType === 2 ? C.LoginType.LOGIN_TYPE_WX : C.LoginType.LOGIN_TYPE_DEBUG,
          loginName,
          token,
        }),
      ).finish();
      const respBytes = await gameSocket.request(MsgId.PLAYER_LOGIN_REQ, MsgId.PLAYER_LOGIN_RESP, reqBytes);
      const resp = C.PlayerLoginResp.decode(respBytes);
      if (resp.code !== C.ErrorCode.OK) {
        throw new Error(getErrorText(resp.code));
      }
      if (resp.serverTimeMs) {
        this.serverTimeOffsetMs = Number(resp.serverTimeMs) - Date.now();
      }
      if (resp.needCreateRole) {
        this.brief = null;
        this.view = 'createRole';
        return;
      }
      if (resp.brief) {
        this.applyBrief(resp.brief);
      }
      this.view = 'world';
      const worldStore = useWorldStore();
      await worldStore.enterMap();
      await worldStore.fetchHeroProfile();
    },

    /**
     * 本服 <-> 跨服同构节点无感直连切服（携带服务端签发的短期 transferToken）
     */
    async transferToNode(targetWsUrl: string, transferToken: string, tipText?: string): Promise<void> {
      if (!targetWsUrl || !transferToken) return;
      this.transferring = true;
      this.loading = true;
      this.disconnectedReason = '';
      try {
        if (tipText) {
          this.showToast(tipText, 2200);
        }
        this.gameWsUrl = targetWsUrl;
        this.token = transferToken;
        gameSocket.disconnect('cross_transfer');
        await gameSocket.connectUrl(targetWsUrl);
        await this.authenticateCurrentSocket(this.loginName, transferToken);
      } finally {
        this.transferring = false;
        this.loading = false;
      }
    },

    async createRole(nickname: string, heroId: number): Promise<void> {
      const cleanName = nickname.trim();
      if (!cleanName) {
        throw new Error('请输入角色昵称');
      }
      this.loading = true;
      try {
        const reqBytes = C.CreateRoleReq.encode(
          C.CreateRoleReq.create({ nickname: cleanName, heroId }),
        ).finish();
        const respBytes = await gameSocket.request(MsgId.CREATE_ROLE_REQ, MsgId.CREATE_ROLE_RESP, reqBytes);
        const resp = C.CreateRoleResp.decode(respBytes);
        if (resp.code !== C.ErrorCode.OK) {
          throw new Error(getErrorText(resp.code));
        }
        if (resp.brief) {
          this.applyBrief(resp.brief);
        }
        this.view = 'world';
        const worldStore = useWorldStore();
        await worldStore.enterMap();
        await worldStore.fetchHeroProfile();
        this.showToast(`欢迎 ${this.brief?.nickname || cleanName} 踏入圣光主城！`);
      } finally {
        this.loading = false;
      }
    },

    async reconnectAfterDrop(): Promise<void> {
      if (this.loginType === 1 && this.loginName) {
        await this.loginWithDebug(this.loginName);
        this.showToast('重连成功');
      } else {
        this.logout();
      }
    },

    logout(): void {
      gameSocket.disconnect('logout');
      useWorldStore().resetWorldState();
      this.brief = null;
      this.token = '';
      this.disconnectedReason = '';
      this.view = 'login';
    },
  },
});
