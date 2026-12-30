<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-header">
        <span>全集群活跃 MMO 地图（MapActor）与 GAS 战斗实时监控</span>
        <div class="toolbar">
          <el-input v-model="mapFilter" placeholder="按 MapKey 或地图名过滤" clearable style="width: 240px" @keyup.enter="loadMaps" />
          <el-button type="primary" :loading="loading" @click="loadMaps">刷新地图列表</el-button>
        </div>
      </div>
    </template>

    <el-table :data="maps" v-loading="loading" stripe border>
      <el-table-column prop="mapKey" label="MapKey" width="130" />
      <el-table-column prop="mapName" label="地图名称" min-width="160" />
      <el-table-column label="承载同构节点" width="150">
        <template #default="{ row }">
          <el-tag :type="row.serverMode === 'cross' ? 'warning' : 'primary'" size="small">
            game{{ row.gameNodeId }} ({{ row.serverMode || 'normal' }})
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="属性" width="120">
        <template #default="{ row }">
          <el-tag :type="row.isPrivate ? 'info' : row.allowPvp ? 'danger' : 'success'" size="small">
            {{ row.isPrivate ? '私人演武房' : row.allowPvp ? 'PVP/PVE' : '安全主城' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="playerCount" label="真人玩家" width="90" />
      <el-table-column prop="aiHeroCount" label="AI英雄" width="80" />
      <el-table-column prop="monsterCount" label="野怪" width="80" />
      <el-table-column label="投射物 / 法阵" width="120">
        <template #default="{ row }">{{ row.projectileCount }} / {{ row.magicFieldCount }}</template>
      </el-table-column>
      <el-table-column label="运维操作" width="290" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="openDetail(row)">实体与GAS详情</el-button>
          <el-button type="warning" link @click="controlMap(row, 'clear_ai', '清空本图全部 AI 英雄')">清空AI</el-button>
          <el-button type="success" link @click="controlMap(row, 'reset_monsters', '重置本图全部野怪')">重置野怪</el-button>
          <el-button v-if="row.isPrivate" type="danger" link @click="controlMap(row, 'close_private', '关闭私人演武房')">强关</el-button>
        </template>
      </el-table-column>
    </el-table>
  </el-card>

  <el-dialog v-model="detailVisible" :title="`MapActor 实时实体与 GAS 快照 - ${detail?.summary?.mapName} (${detail?.summary?.mapKey})`" width="880px">
    <el-descriptions v-if="detail?.summary" :column="4" border size="small" style="margin-bottom: 14px">
      <el-descriptions-item label="承载节点">game{{ detail.summary.gameNodeId }}</el-descriptions-item>
      <el-descriptions-item label="真人/AI">{{ detail.summary.playerCount }} / {{ detail.summary.aiHeroCount }}</el-descriptions-item>
      <el-descriptions-item label="野怪数">{{ detail.summary.monsterCount }}</el-descriptions-item>
      <el-descriptions-item label="投射物/法阵">{{ detail.summary.projectileCount }} / {{ detail.summary.magicFieldCount }}</el-descriptions-item>
    </el-descriptions>
    <el-table v-if="detail" :data="detail.entities" border size="small" max-height="420">
      <el-table-column prop="entityId" label="实体ID" width="75" />
      <el-table-column label="类型" width="80">
        <template #default="{ row }">
          <el-tag :type="row.entityType === 1 ? 'success' : row.entityType === 2 ? 'warning' : 'danger'" size="small">
            {{ row.entityType === 1 ? '玩家' : row.entityType === 2 ? 'AI英雄' : '野怪' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="name" label="名称" width="120" />
      <el-table-column prop="level" label="Lv" width="55" />
      <el-table-column label="HP / 护盾 / MP" width="160">
        <template #default="{ row }">{{ row.hp }}/{{ row.hpMax }} (盾{{ row.shield }}) · 蓝{{ row.mp }}</template>
      </el-table-column>
      <el-table-column label="坐标" width="110">
        <template #default="{ row }">{{ Math.round(row.x) }}, {{ Math.round(row.y) }}</template>
      </el-table-column>
      <el-table-column label="激活 Tags" min-width="140">
        <template #default="{ row }">{{ (row.tags || []).join(', ') || '-' }}</template>
      </el-table-column>
      <el-table-column label="激活 Statuses" min-width="140">
        <template #default="{ row }">{{ (row.statuses || []).join(', ') || '-' }}</template>
      </el-table-column>
    </el-table>
  </el-dialog>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { mapOpsApi, type ActiveMapItem, type MapDetailSnapshot } from '@/api/modules'

const mapFilter = ref('')
const loading = ref(false)
const maps = ref<ActiveMapItem[]>([])
const detailVisible = ref(false)
const detail = ref<MapDetailSnapshot | null>(null)

async function loadMaps() {
  loading.value = true
  try {
    const res = await mapOpsApi.listMaps({ key: mapFilter.value.trim() || undefined })
    maps.value = res.items || []
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

async function openDetail(row: ActiveMapItem) {
  try {
    detail.value = await mapOpsApi.getMapDetail(row.gameNodeId, row.mapKey)
    detailVisible.value = true
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function controlMap(row: ActiveMapItem, action: string, label: string) {
  try {
    const { value } = await ElMessageBox.prompt(`确认对地图 ${row.mapName} (${row.mapKey}) 执行【${label}】？`, '地图运维控制', {
      inputValue: `运维执行 ${label}`
    })
    const res = await mapOpsApi.controlMap({
      gameNodeId: row.gameNodeId,
      mapKey: row.mapKey,
      action,
      reason: value || label
    })
    ElMessage.success(res.message || '执行成功')
    await loadMaps()
  } catch (err) {
    if (err !== 'cancel' && err !== 'close') {
      ElMessage.error((err as Error).message || '操作失败')
    }
  }
}

onMounted(loadMaps)
</script>

<style scoped>
.card-header { display: flex; justify-content: space-between; align-items: center; }
.toolbar { display: flex; gap: 8px; }
</style>
