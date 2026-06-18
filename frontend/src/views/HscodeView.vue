<script setup>
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { searchHscodes } from '../api'

const allData = ref([])
const loading = ref(false)
const searchQuery = ref('')
const categoryFilter = ref('')

onMounted(async () => {
  await loadData()
})

async function loadData(q) {
  loading.value = true
  try {
    const res = await searchHscodes(q || '')
    allData.value = res.data
  } catch (e) {
    ElMessage.error('加载数据失败')
  } finally {
    loading.value = false
  }
}

const categories = computed(() => {
  const set = new Set(allData.value.map((h) => h.category))
  return [...set]
})

const filteredData = computed(() => {
  return allData.value.filter((h) => {
    if (categoryFilter.value && h.category !== categoryFilter.value) return false
    return true
  })
})

function pct(r) {
  return (r * 100).toFixed(r === 0 ? 0 : r < 0.1 ? 1 : 0) + '%'
}

function categoryTagType(c) {
  const map = {
    electronics: '', food: 'success', cosmetics: 'warning',
    apparel: 'info', vehicle: 'danger', machinery: '',
    daily: 'success', chemicals: 'warning',
  }
  return map[c] || 'info'
}
</script>

<template>
  <div>
    <h2 class="page-title">HS 编码查询</h2>
    <p class="page-desc">中国常见进口商品 HS 编码及税率参考数据（共 {{ allData.length }} 条）</p>

    <el-card shadow="never" class="filter-card">
      <el-input
        v-model="searchQuery"
        placeholder="搜索商品名称 / HS 编码 / 品类（中文或英文）"
        clearable
        style="max-width: 420px; margin-right: 12px"
        @keyup.enter="loadData(searchQuery)"
        @clear="loadData('')"
      >
        <template #append>
          <el-button @click="loadData(searchQuery)" :icon="'Search'">搜索</el-button>
        </template>
      </el-input>
      <el-select v-model="categoryFilter" placeholder="按品类筛选" clearable style="width: 180px">
        <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
      </el-select>
    </el-card>

    <el-table :data="filteredData" v-loading="loading" stripe style="width: 100%; margin-top: 16px">
      <el-table-column prop="code" label="HS 编码" width="140" />
      <el-table-column prop="description" label="商品名称" min-width="180" />
      <el-table-column prop="description_en" label="英文名称" min-width="160" show-overflow-tooltip />
      <el-table-column label="品类" width="120">
        <template #default="{ row }">
          <el-tag size="small" :type="categoryTagType(row.category)">{{ row.category }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="关税" width="80" align="right">
        <template #default="{ row }">{{ pct(row.duty_rate) }}</template>
      </el-table-column>
      <el-table-column label="增值税" width="80" align="right">
        <template #default="{ row }">{{ pct(row.vat_rate) }}</template>
      </el-table-column>
      <el-table-column label="消费税" width="80" align="right">
        <template #default="{ row }">{{ pct(row.consumption_tax) }}</template>
      </el-table-column>
      <el-table-column prop="unit" label="单位" width="70" />
      <el-table-column prop="note" label="备注" min-width="140" show-overflow-tooltip />
    </el-table>

    <el-alert type="warning" :closable="false" class="disclaimer">
      <template #title>
        税率数据基于中国海关公开信息整理，仅供参考。实际进口税率以海关核定及最新政策为准。
      </template>
    </el-alert>
  </div>
</template>

<style scoped>
.filter-card {
  margin-bottom: 0;
}
.disclaimer {
  margin-top: 16px;
}
</style>
