<template>
  <div class="viewport-shell">
    <div class="stage-16x9" :style="stageStyle">
      <LoginView v-if="authStore.view === 'login'" />
      <CreateRoleView v-else-if="authStore.view === 'createRole'" />
      <WorldView v-else />

      <!-- 断线重连浮层 -->
      <div v-if="authStore.disconnectedReason && authStore.view !== 'login'" class="modal-mask">
        <div class="modal-box reconnect-box">
          <div class="modal-header">
            <h3>网络连接已断开</h3>
          </div>
          <div class="rc-body">
            <p>{{ authStore.disconnectedReason }}</p>
            <div class="rc-btns">
              <button class="btn-secondary" @click="authStore.logout()">返回登录</button>
              <button class="btn-gold" :disabled="authStore.loading" @click="onReconnect">
                {{ authStore.loading ? '重连中...' : '立即重连' }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 全局 Toast -->
      <transition name="toast-fade">
        <div v-if="authStore.toastText" class="global-toast">
          {{ authStore.toastText }}
        </div>
      </transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useAuthStore } from './stores/authStore';
import LoginView from './views/LoginView.vue';
import CreateRoleView from './views/CreateRoleView.vue';
import WorldView from './views/WorldView.vue';

const authStore = useAuthStore();
const scale = ref(1);

function updateScale() {
  const sx = window.innerWidth / 1280;
  const sy = window.innerHeight / 720;
  scale.value = Math.min(sx, sy);
}

const stageStyle = computed(() => ({
  transform: `scale(${scale.value})`,
}));

async function onReconnect() {
  try {
    await authStore.reconnectAfterDrop();
  } catch (err) {
    authStore.showToast((err as Error).message);
  }
}

onMounted(() => {
  updateScale();
  window.addEventListener('resize', updateScale);
});

onUnmounted(() => {
  window.removeEventListener('resize', updateScale);
});
</script>

<style scoped>
.viewport-shell {
  width: 100vw;
  height: 100vh;
  background: #030712;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.stage-16x9 {
  position: relative;
  width: 1280px;
  height: 720px;
  flex-shrink: 0;
  transform-origin: center center;
  overflow: hidden;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.8);
  border: 1px solid #1e293b;
}

.global-toast {
  position: absolute;
  top: 62px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 100;
  background: rgba(15, 23, 42, 0.96);
  border: 1px solid #fbbf24;
  color: #fef3c7;
  padding: 9px 22px;
  border-radius: 22px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.55);
  pointer-events: none;
}

.toast-fade-enter-active,
.toast-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.toast-fade-enter-from,
.toast-fade-leave-to {
  opacity: 0;
  transform: translate(-50%, -8px);
}

.reconnect-box {
  width: 380px;
}

.rc-body {
  padding: 20px;
  text-align: center;
}

.rc-body p {
  margin: 0 0 18px;
  color: #e2e8f0;
  font-size: 14px;
}

.rc-btns {
  display: flex;
  justify-content: center;
  gap: 12px;
}
</style>
