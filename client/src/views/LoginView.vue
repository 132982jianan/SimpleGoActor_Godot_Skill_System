<template>
  <div class="login-page">
    <div class="bg-glow"></div>
    <div class="login-card">
      <div class="brand-badge">SimpleGoActor · MMO GAS</div>
      <h1>多英雄 GAS 技能系统 MMO</h1>
      <p class="subtitle">
        Go 1.27.5 无锁 Actor 同构架构（本服 ↔ 跨服传送） · 100% Excel 配置驱动老李 GAS · 6 英雄 36 技能
      </p>

      <div v-if="authStore.kickedMessage" class="alert-box">
        {{ authStore.kickedMessage }}
      </div>

      <div class="form-group">
        <label>登录账号（LoginName）</label>
        <input
          v-model="accountInput"
          type="text"
          maxlength="32"
          placeholder="输入自定义账号名，如 hero01（双开请用不同账号）"
          @keyup.enter="onLogin"
        />
      </div>

      <div class="quick-accounts">
        <span>快捷账号：</span>
        <button class="chip" @click="accountInput = 'hero01'">hero01</button>
        <button class="chip" @click="accountInput = 'hero02'">hero02</button>
        <button class="chip" @click="accountInput = 'mage01'">mage01</button>
        <button class="chip" @click="accountInput = 'paladin01'">paladin01</button>
      </div>

      <div v-if="errorMsg" class="error-text">{{ errorMsg }}</div>

      <button class="btn-gold login-btn" :disabled="authStore.loading" @click="onLogin">
        {{ authStore.loading ? '连接游戏服中...' : '进入 MMO 世界' }}
      </button>

      <div class="feature-strip">
        <div>⚔️ 6 大英雄 × 6 技能 + 18 天赋</div>
        <div>🌐 本服主城 / 荒野地牢 ↔ 跨服竞技场传送</div>
        <div>🔍 内置 GAS 行为树 / Tag / Status 实时透视</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useAuthStore } from '../stores/authStore';

const authStore = useAuthStore();
const accountInput = ref(authStore.lastAccount || 'hero01');
const errorMsg = ref('');

async function onLogin() {
  errorMsg.value = '';
  try {
    await authStore.loginWithDebug(accountInput.value);
  } catch (err) {
    errorMsg.value = (err as Error).message || '登录失败';
  }
}

onMounted(() => {
  void authStore.loadBulletins();
});
</script>

<style scoped>
.login-page {
  width: 100%;
  height: 100%;
  background: radial-gradient(circle at 50% 25%, #1e1b4b 0%, #090d1a 60%, #030712 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.bg-glow {
  position: absolute;
  width: 680px;
  height: 680px;
  background: radial-gradient(circle, rgba(245, 158, 11, 0.14), transparent 70%);
  pointer-events: none;
}

.login-card {
  width: 500px;
  background: rgba(15, 23, 42, 0.92);
  border: 1px solid #334155;
  border-radius: 18px;
  padding: 34px 36px;
  box-shadow: 0 28px 70px rgba(0, 0, 0, 0.72);
  z-index: 2;
}

.brand-badge {
  display: inline-block;
  font-size: 11px;
  letter-spacing: 1px;
  text-transform: uppercase;
  color: #fbbf24;
  background: rgba(245, 158, 11, 0.12);
  border: 1px solid rgba(251, 191, 36, 0.35);
  padding: 4px 10px;
  border-radius: 999px;
  margin-bottom: 12px;
}

h1 {
  margin: 0 0 8px;
  font-size: 26px;
  color: #f8fafc;
}

.subtitle {
  margin: 0 0 22px;
  font-size: 12.5px;
  line-height: 1.55;
  color: #94a3b8;
}

.alert-box {
  background: rgba(220, 38, 38, 0.16);
  border: 1px solid #ef4444;
  color: #fecaca;
  padding: 10px 12px;
  border-radius: 8px;
  font-size: 13px;
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  font-size: 13px;
  color: #cbd5e1;
  margin-bottom: 8px;
}

.form-group input {
  width: 100%;
  background: #020617;
  border: 1px solid #475569;
  color: #f8fafc;
  padding: 12px 14px;
  border-radius: 10px;
  font-size: 15px;
  outline: none;
}

.form-group input:focus {
  border-color: #f59e0b;
}

.quick-accounts {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 12px 0 18px;
  font-size: 12px;
  color: #94a3b8;
}

.chip {
  background: #1e293b;
  border: 1px solid #334155;
  color: #cbd5e1;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
}

.chip:hover {
  border-color: #fbbf24;
  color: #fde68a;
}

.error-text {
  color: #f87171;
  font-size: 13px;
  margin-bottom: 12px;
}

.login-btn {
  width: 100%;
  padding: 12px;
  font-size: 15px;
}

.feature-strip {
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px solid #1e293b;
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  color: #94a3b8;
}
</style>
