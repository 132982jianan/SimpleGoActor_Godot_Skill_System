import { simplegoactor } from '../proto/clientProto';

const E = simplegoactor.client.ErrorCode;

const ERROR_TEXT: Record<number, string> = {
  [E.OK]: '操作成功',
  [E.UNKNOWN]: '服务器内部错误',
  [E.INVALID_PARAM]: '请求参数非法',
  [E.NOT_LOGGED_IN]: '请先完成登录',
  [E.SERVICE_UNAVAILABLE]: '远端服务暂不可用',
  [E.CONFIG_NOT_FOUND]: '配置项不存在',
  [E.LOGIN_INVALID_ACCOUNT]: '账号名或登录方式不合法',
  [E.LOGIN_TOKEN_INVALID]: '登录票据无效或已过期，请重新登录',
  [E.LOGIN_ACCOUNT_BLOCKED]: '账号已被封禁',
  [E.LOGIN_ALREADY_ONLINE]: '当前会话已登录',
  [E.LOGIN_NEED_CREATE_ROLE]: '请先创建角色',
  [E.ROLE_ALREADY_EXISTS]: '该账号已创建过角色',
  [E.ROLE_NICKNAME_INVALID]: '昵称长度需为 1~16 个字符',
  [E.HERO_NOT_FOUND]: '目标英雄不存在',
  [E.HERO_ATTR_POINTS_NOT_ENOUGH]: '剩余属性点不足',
  [E.HERO_TALENT_NOT_FOUND]: '天赋不存在或不属于当前英雄',
  [E.HERO_TALENT_ALREADY_LEARNED]: '该天赋已学习',
  [E.HERO_TALENT_POINTS_NOT_ENOUGH]: '剩余天赋点不足',
  [E.MAP_NOT_FOUND]: '目标地图或私人演武房不存在',
  [E.MAP_NOT_IN_MAP]: '当前不在地图场景中',
  [E.MAP_PORTAL_TOO_FAR]: '距离传送阵过远',
  [E.MAP_PRIVATE_FULL]: '私人演武房人数已满',
  [E.MAP_SPAWN_NOT_ALLOWED]: '当前地图不允许召唤 AI 或野怪（请前往竞技场/荒野/私人房）',
  [E.GAS_ABILITY_NOT_LEARNED]: '尚未学会该技能',
  [E.GAS_ABILITY_DISABLED]: '该技能为被动技能或已禁用',
  [E.GAS_ABILITY_IN_COOLDOWN]: '技能冷却中或充能不足',
  [E.GAS_ABILITY_COST_NOT_ENOUGH]: '法力或生命不足',
  [E.GAS_CASTER_DEAD]: '角色已阵亡，请点击复活',
  [E.GAS_CASTER_STUNNED]: '处于眩晕状态，无法施放该技能',
  [E.GAS_CASTER_SILENCED]: '处于沉默状态，无法施放该技能',
  [E.GAS_CASTER_ROOTED]: '处于定身状态，无法移动',
  [E.GAS_TARGET_OUT_OF_RANGE]: '目标超出施法射程',
  [E.GAS_SAFE_ZONE_FORBIDDEN]: '安全区禁止攻击敌方',
  [E.GAS_RESPAWN_NOT_READY]: '复活倒计时尚未结束',
  [E.CHAT_CONTENT_INVALID]: '聊天内容为空或超出长度限制',
};

export function getErrorText(code: number | null | undefined): string {
  if (code == null) return '未知错误';
  return ERROR_TEXT[code] || `操作失败（错误码 ${code}）`;
}
