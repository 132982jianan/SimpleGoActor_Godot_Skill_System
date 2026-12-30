<script setup lang="ts">
import { computed } from 'vue';
import { useWorldStore } from '../../stores/worldStore';
import { lubanTables } from '../../config/lubanLoader';

const worldStore = useWorldStore();

const snap = computed(() => worldStore.debugSnap);

const targetEntity = computed(() => {
  const id = worldStore.debugTargetId || worldStore.meEntityId;
  return worldStore.entities.get(id) || null;
});

function inspectSelf(): void {
  if (worldStore.meEntityId > 0) {
    worldStore.selectedEntityId = worldStore.meEntityId;
    void worldStore.subscribeDebug(worldStore.meEntityId);
  }
}

function closeDrawer(): void {
  worldStore.debugOpen = false;
  void worldStore.subscribeDebug(0);
}

function tagColor(tagId: string): string {
  return lubanTables.TbTagConfig.get(tagId)?.color || '#94a3b8';
}

function tagLabel(tagId: string): string {
  return lubanTables.TbTagConfig.get(tagId)?.displayName || tagId;
}

function formatNum(v: number | null | undefined): string {
  if (v === null || v === undefined) return '0';
  return Number.isInteger(v) ? String(v) : v.toFixed(1);
}

function formatRemain(ms: number | null | undefined): string {
  if (ms === null || ms === undefined || ms < 0) return '永久';
  return `${(ms / 1000).toFixed(1)}s`;
}
</script>

<template>
  <aside v-if="worldStore.debugOpen" class="gas-drawer">
    <div class="drawer-head">
      <div>
        <div class="drawer-title">GAS 实时调试面板</div>
        <div class="drawer-sub">
          观测目标：
          <span class="highlight">{{ snap?.entityName || targetEntity?.name || '未选中' }}</span>
          <span class="id-pill">#{{ snap?.entityId || worldStore.debugTargetId }}</span>
        </div>
      </div>
      <div class="head-actions">
        <button class="mini-btn" @click="inspectSelf">看自己</button>
        <button class="mini-btn close-btn" @click="closeDrawer">✕</button>
      </div>
    </div>

    <div class="drawer-body" v-if="snap">
      <!-- 1. BehaviorTree 运行态 -->
      <section class="sec">
        <div class="sec-title">BehaviorTree 技能状态机</div>
        <div class="bt-box">
          <span class="bt-dot" :class="{ active: snap.activeBtNode && snap.activeBtNode !== 'IDLE' }"></span>
          <span class="bt-node">{{ snap.activeBtNode || 'IDLE (空闲)' }}</span>
        </div>
      </section>

      <!-- 2. TagContainer (引用计数 + 层级继承) -->
      <section class="sec">
        <div class="sec-title">TagContainer 层级标签 ({{ snap.tags?.length || 0 }})</div>
        <div v-if="snap.tags && snap.tags.length > 0" class="tag-grid">
          <div
            v-for="(t, idx) in snap.tags"
            :key="t.tagId || idx"
            class="tag-chip"
            :style="{ borderColor: tagColor(t.tagId || ''), color: tagColor(t.tagId || '') }"
            :title="`继承父标签: ${(t.parents || []).join(' -> ') || '无'}`"
          >
            <span>{{ t.displayName || tagLabel(t.tagId || '') }}</span>
            <span class="tag-code">{{ t.tagId }}</span>
            <span class="ref-badge">×{{ t.refCount }}</span>
          </div>
        </div>
        <div v-else class="empty-tip">当前无激活标签（点击地图任意单位可切换观测）</div>
      </section>

      <!-- 3. Status 列表 -->
      <section class="sec">
        <div class="sec-title">Status Buff/Debuff ({{ snap.statuses?.length || 0 }})</div>
        <div v-if="snap.statuses && snap.statuses.length > 0" class="status-list">
          <div v-for="(st, idx) in snap.statuses" :key="st.statusId || idx" class="status-row" :class="(st.category || '').toLowerCase()">
            <div class="st-main">
              <span class="st-name">{{ st.name }}</span>
              <span class="st-cat">{{ st.category }}</span>
            </div>
            <div class="st-meta">
              <span>层数 {{ st.stacks }}</span>
              <span>剩余 {{ formatRemain(st.remainMs) }}</span>
            </div>
          </div>
        </div>
        <div v-else class="empty-tip">当前无生效状态</div>
      </section>

      <!-- 4. AttributeSet & Modifiers -->
      <section class="sec">
        <div class="sec-title">AttributeSet 属性与修饰器 ({{ snap.attrs?.length || 0 }})</div>
        <div class="attr-list">
          <div v-for="(a, idx) in snap.attrs || []" :key="a.attrId || idx" class="attr-row">
            <div class="attr-top">
              <span class="attr-id">{{ a.attrId }}</span>
              <span class="attr-val">
                {{ formatNum(a.finalValue) }}
                <small class="attr-base">(基 {{ formatNum(a.baseValue) }})</small>
              </span>
            </div>
            <div v-if="a.modifiers && a.modifiers.length > 0" class="mod-list">
              <span v-for="(m, midx) in a.modifiers" :key="midx" class="mod-pill">
                {{ m }}
              </span>
            </div>
          </div>
        </div>
      </section>

      <!-- 5. EventBus 事件日志 -->
      <section class="sec">
        <div class="sec-title">EventBus 战斗事件总线 ({{ snap.recentEvents?.length || 0 }})</div>
        <div v-if="snap.recentEvents && snap.recentEvents.length > 0" class="event-list">
          <div v-for="(ev, idx) in [...snap.recentEvents].reverse()" :key="idx" class="event-item">
            {{ ev }}
          </div>
        </div>
        <div v-else class="empty-tip">等待技能施放或受击事件...</div>
      </section>
    </div>

    <div v-else class="drawer-empty">
      正在同步 GAS 调试快照...
    </div>
  </aside>
</template>

<style scoped>
.gas-drawer {
  position: fixed;
  top: 56px;
  right: 10px;
  bottom: 112px;
  width: 340px;
  background: rgba(11, 18, 32, 0.94);
  border: 1px solid rgba(56, 189, 248, 0.35);
  border-radius: 12px;
  backdrop-filter: blur(10px);
  display: flex;
  flex-direction: column;
  z-index: 30;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.55);
  color: #e2e8f0;
  font-size: 12px;
}
.drawer-head {
  padding: 10px 12px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.16);
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.drawer-title {
  font-size: 13px;
  font-weight: 700;
  color: #38bdf8;
}
.drawer-sub {
  margin-top: 2px;
  color: #94a3b8;
  font-size: 11px;
}
.highlight {
  color: #f8fafc;
  font-weight: 600;
}
.id-pill {
  margin-left: 4px;
  color: #64748b;
}
.head-actions {
  display: flex;
  gap: 6px;
}
.mini-btn {
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid rgba(148, 163, 184, 0.3);
  background: rgba(30, 41, 59, 0.85);
  color: #e2e8f0;
  cursor: pointer;
  font-size: 11px;
}
.mini-btn:hover {
  border-color: #38bdf8;
}
.close-btn {
  color: #fca5a5;
}
.drawer-body {
  flex: 1;
  overflow-y: auto;
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.drawer-empty {
  padding: 24px;
  text-align: center;
  color: #94a3b8;
}
.sec {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.sec-title {
  font-size: 11px;
  font-weight: 700;
  color: #94a3b8;
  text-transform: uppercase;
  letter-spacing: 0.4px;
}
.bt-box {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background: rgba(15, 23, 42, 0.9);
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 8px;
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}
.bt-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #475569;
}
.bt-dot.active {
  background: #22c55e;
  box-shadow: 0 0 8px #22c55e;
}
.bt-node {
  color: #f8fafc;
}
.tag-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.tag-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 6px;
  border-radius: 6px;
  border: 1px solid;
  background: rgba(15, 23, 42, 0.8);
  font-size: 11px;
}
.tag-code {
  opacity: 0.65;
  font-size: 10px;
}
.ref-badge {
  background: rgba(255, 255, 255, 0.12);
  padding: 0 4px;
  border-radius: 4px;
  font-weight: 700;
}
.status-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.status-row {
  padding: 6px 8px;
  border-radius: 7px;
  background: rgba(30, 41, 59, 0.72);
  border-left: 3px solid #38bdf8;
}
.status-row.debuff,
.status-row.dot {
  border-left-color: #f97316;
}
.status-row.control {
  border-left-color: #ef4444;
}
.status-row.buff,
.status-row.aura {
  border-left-color: #22c55e;
}
.st-main {
  display: flex;
  justify-content: space-between;
  font-weight: 600;
}
.st-cat {
  font-size: 10px;
  color: #94a3b8;
}
.st-meta {
  display: flex;
  justify-content: space-between;
  margin-top: 2px;
  color: #cbd5e1;
  font-size: 11px;
}
.attr-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.attr-row {
  padding: 5px 8px;
  border-radius: 6px;
  background: rgba(15, 23, 42, 0.75);
  border: 1px solid rgba(148, 163, 184, 0.1);
}
.attr-top {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
}
.attr-id {
  color: #cbd5e1;
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
}
.attr-val {
  color: #38bdf8;
  font-weight: 700;
}
.attr-base {
  color: #64748b;
  font-weight: 400;
  margin-left: 4px;
}
.mod-list {
  margin-top: 3px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.mod-pill {
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(56, 189, 248, 0.16);
  color: #7dd3fc;
}
.event-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-height: 150px;
  overflow-y: auto;
}
.event-item {
  font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
  font-size: 10.5px;
  color: #cbd5e1;
  padding: 3px 6px;
  background: rgba(15, 23, 42, 0.7);
  border-radius: 4px;
  word-break: break-all;
}
.empty-tip {
  color: #64748b;
  font-size: 11px;
  padding: 4px 0;
}
</style>
