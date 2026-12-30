<template>
  <el-card shadow="never">
    <template #header>
      <div class="card-header">
        <span>MMO 玩家角色查询与成长/英雄/传送调参</span>
        <div class="search-bar">
          <el-input v-model="keyword" placeholder="玩家ID / 账号名 / 昵称（留空查最近50人）" clearable style="width: 300px" @keyup.enter="loadPlayers" />
          <el-button type="primary" :loading="loading" @click="loadPlayers">查询</el-button>
        </div>
      </div>
    </template>

    <el-table :data="players" v-loading="loading" stripe border>
      <el-table-column prop="playerId" label="玩家ID" width="100" />
      <el-table-column prop="nickname" label="角色昵称" min-width="120" />
      <el-table-column label="英雄职业" width="110">
        <template #default="{ row }">
          <el-tag size="small">{{ heroName(row.heroId) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="level" label="等级" width="70" />
      <el-table-column label="剩余点数(属/天)" width="130">
        <template #default="{ row }">{{ row.freeAttrPoints }} / {{ row.freeTalentPoints }}</template>
      </el-table-column>
      <el-table-column label="所在地图" min-width="140">
        <template #default="{ row }">{{ row.currentMapId }} ({{ row.currentMapKey || '-' }})</template>
      </el-table-column>
      <el-table-column label="PVP / 刷怪" width="110">
        <template #default="{ row }">{{ row.pvpKills }} / {{ row.monsterKills }}</template>
      </el-table-column>
      <el-table-column label="在线状态" width="120">
        <template #default="{ row }">
          <el-tag :type="row.online ? 'success' : 'info'" size="small">
            {{ row.online ? `在线(game${row.gameNodeId})` : '离线' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="130" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="openGrowthDialog(row)">成长 / GM 调参</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="`MMO 角色调参 - ${selectedPlayer?.nickname} (ID:${selectedPlayer?.playerId})`" width="480px">
      <el-form :model="form" label-width="110px">
        <el-form-item label="等级增减">
          <el-input-number v-model="form.levelDelta" :step="1" style="width: 220px" />
        </el-form-item>
        <el-form-item label="属性点增减">
          <el-input-number v-model="form.attrPointsDelta" :step="5" style="width: 220px" />
        </el-form-item>
        <el-form-item label="天赋点增减">
          <el-input-number v-model="form.talentPointsDelta" :step="1" style="width: 220px" />
        </el-form-item>
        <el-form-item label="强制切换英雄">
          <el-select v-model="form.switchHeroId" style="width: 220px">
            <el-option :value="0" label="保持不变" />
            <el-option :value="1" label="1 - 狂战士" />
            <el-option :value="2" label="2 - 元素法师" />
            <el-option :value="3" label="3 - 暗影毒刃" />
            <el-option :value="4" label="4 - 圣光牧师" />
            <el-option :value="5" label="5 - 疾风游侠" />
            <el-option :value="6" label="6 - 圣骑士" />
          </el-select>
        </el-form-item>
        <el-form-item label="强制传送地图">
          <el-select v-model="form.teleportMapId" style="width: 220px">
            <el-option :value="0" label="保持不变" />
            <el-option :value="1001" label="1001 - 圣光演武主城(本服)" />
            <el-option :value="1002" label="1002 - 荣耀英雄竞技场(跨服)" />
            <el-option :value="1003" label="1003 - 暗影荒野地牢(本服)" />
          </el-select>
        </el-form-item>
        <el-form-item label="操作原因">
          <el-input v-model="form.reason" placeholder="例如：测试技能发放天赋点" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitGrowth">确认执行</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { playerApi, type PlayerSummaryItem } from '@/api/modules'

const HERO_NAMES: Record<number, string> = {
  1: '狂战士',
  2: '元素法师',
  3: '暗影毒刃',
  4: '圣光牧师',
  5: '疾风游侠',
  6: '圣骑士'
}

const keyword = ref('')
const loading = ref(false)
const players = ref<PlayerSummaryItem[]>([])
const dialogVisible = ref(false)
const submitting = ref(false)
const selectedPlayer = ref<PlayerSummaryItem | null>(null)
const form = reactive({
  levelDelta: 0,
  attrPointsDelta: 10,
  talentPointsDelta: 3,
  switchHeroId: 0,
  teleportMapId: 0,
  reason: 'GM发放测试成长点数'
})

function heroName(id: number): string {
  return HERO_NAMES[id] || `英雄#${id}`
}

async function loadPlayers() {
  loading.value = true
  try {
    players.value = await playerApi.search({ keyword: keyword.value.trim() || undefined })
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    loading.value = false
  }
}

function openGrowthDialog(player: PlayerSummaryItem) {
  selectedPlayer.value = player
  form.levelDelta = 0
  form.attrPointsDelta = 10
  form.talentPointsDelta = 3
  form.switchHeroId = 0
  form.teleportMapId = 0
  form.reason = 'GM发放测试成长点数'
  dialogVisible.value = true
}

async function submitGrowth() {
  if (!selectedPlayer.value) return
  submitting.value = true
  try {
    const res = await playerApi.modifyGrowth({
      playerId: selectedPlayer.value.playerId,
      levelDelta: form.levelDelta,
      attrPointsDelta: form.attrPointsDelta,
      talentPointsDelta: form.talentPointsDelta,
      switchHeroId: form.switchHeroId,
      teleportMapId: form.teleportMapId,
      reason: form.reason
    })
    ElMessage.success(
      `调参成功：Lv.${res.level} / 属性点 ${res.freeAttrPoints} / 天赋点 ${res.freeTalentPoints}${res.online ? '（已实时推送在线客户端）' : '（离线落库）'}`
    )
    dialogVisible.value = false
    await loadPlayers()
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    submitting.value = false
  }
}

onMounted(loadPlayers)
</script>

<style scoped>
.card-header { display: flex; justify-content: space-between; align-items: center; }
.search-bar { display: flex; gap: 8px; }
</style>
