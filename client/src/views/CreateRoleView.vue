<template>
  <div class="create-page">
    <div class="create-container">
      <div class="header-row">
        <div>
          <h2>选择你的初始英雄</h2>
          <p>6 大职业均可在进入世界后随时一键切换 · 每位英雄配备 6 个 GAS 技能与 3 个专属天赋</p>
        </div>
        <button class="btn-secondary" @click="authStore.logout()">返回登录</button>
      </div>

      <div class="hero-grid">
        <div
          v-for="hero in heroes"
          :key="hero.id"
          class="hero-card"
          :class="{ selected: selectedHeroId === hero.id }"
          :style="{ '--hero-color': hero.color }"
          @click="selectedHeroId = hero.id"
        >
          <div class="hero-top">
            <span class="hero-dot" :style="{ background: hero.color }"></span>
            <div class="hero-name">{{ hero.name }}</div>
            <div class="hero-title">{{ hero.title }}</div>
          </div>
          <p class="hero-desc">{{ hero.desc }}</p>
          <div class="hero-stats">
            <span>力 {{ hero.baseStrength }}</span>
            <span>智 {{ hero.baseIntelligence }}</span>
            <span>敏 {{ hero.baseAgility }}</span>
            <span>耐 {{ hero.baseVitality }}</span>
          </div>
          <div class="skill-tags">
            <span v-for="ab in getHeroAbilities(hero.abilityIds)" :key="ab.id" class="skill-pill">
              {{ ab.name }}
            </span>
          </div>
        </div>
      </div>

      <div class="footer-bar">
        <div class="nick-input-wrap">
          <label>角色昵称</label>
          <input v-model="nickname" type="text" maxlength="16" placeholder="输入 1~16 位角色昵称" @keyup.enter="onCreate" />
          <button class="btn-secondary" @click="onRandomName">🎲 随机昵称</button>
        </div>
        <div class="submit-wrap">
          <span v-if="errorMsg" class="err-msg">{{ errorMsg }}</span>
          <button class="btn-gold create-btn" :disabled="authStore.loading" @click="onCreate">
            {{ authStore.loading ? '创建中...' : '创建角色并进入圣光主城' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useAuthStore } from '../stores/authStore';
import { generateRandomNickname, lubanTables } from '../config/lubanLoader';

const authStore = useAuthStore();
const heroes = lubanTables.TbHeroConfig.getDataList();
const selectedHeroId = ref(1);
const nickname = ref(generateRandomNickname());
const errorMsg = ref('');

function getHeroAbilities(ids: number[]) {
  return ids.map((id) => lubanTables.TbAbilityConfig.get(id)).filter((x): x is NonNullable<typeof x> => Boolean(x));
}

function onRandomName() {
  nickname.value = generateRandomNickname();
}

async function onCreate() {
  errorMsg.value = '';
  try {
    await authStore.createRole(nickname.value, selectedHeroId.value);
  } catch (err) {
    errorMsg.value = (err as Error).message || '创角失败';
  }
}
</script>

<style scoped>
.create-page {
  width: 100%;
  height: 100%;
  background: radial-gradient(circle at 50% 10%, #172554 0%, #090d1a 65%, #030712 100%);
  padding: 26px 34px;
  display: flex;
  flex-direction: column;
}

.create-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-row h2 {
  margin: 0;
  color: #fbbf24;
  font-size: 22px;
}

.header-row p {
  margin: 4px 0 0;
  font-size: 13px;
  color: #94a3b8;
}

.hero-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
  flex: 1;
}

.hero-card {
  background: rgba(15, 23, 42, 0.88);
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 14px 16px;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: all 0.16s ease;
}

.hero-card:hover {
  border-color: #64748b;
  transform: translateY(-2px);
}

.hero-card.selected {
  border-color: var(--hero-color);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--hero-color) 40%, transparent);
  background: rgba(30, 41, 59, 0.94);
}

.hero-top {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hero-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.hero-name {
  font-size: 16px;
  font-weight: 700;
  color: #f8fafc;
}

.hero-title {
  margin-left: auto;
  font-size: 11px;
  color: #cbd5e1;
  background: rgba(255, 255, 255, 0.08);
  padding: 2px 8px;
  border-radius: 999px;
}

.hero-desc {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  color: #94a3b8;
}

.hero-stats {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: #fde68a;
  font-weight: 600;
}

.skill-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: auto;
}

.skill-pill {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: 6px;
  background: rgba(2, 6, 23, 0.75);
  border: 1px solid #334155;
  color: #cbd5e1;
}

.footer-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: rgba(15, 23, 42, 0.94);
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 14px 18px;
}

.nick-input-wrap {
  display: flex;
  align-items: center;
  gap: 10px;
}

.nick-input-wrap label {
  font-size: 13px;
  color: #cbd5e1;
}

.nick-input-wrap input {
  width: 240px;
  background: #020617;
  border: 1px solid #475569;
  color: #f8fafc;
  padding: 8px 12px;
  border-radius: 8px;
  font-size: 14px;
}

.submit-wrap {
  display: flex;
  align-items: center;
  gap: 14px;
}

.err-msg {
  color: #f87171;
  font-size: 13px;
}

.create-btn {
  padding: 10px 26px;
  font-size: 14px;
}
</style>
