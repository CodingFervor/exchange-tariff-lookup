<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { searchHscodes, calculateTariff } from '../api'

const hsOptions = ref([])
const selectedHs = ref('')
const dutyValue = ref(10000)
const originCountry = ref('US')
const result = ref(null)
const loading = ref(false)

const originOptions = [
  { value: 'US', label: '美国 (US)' },
  { value: 'JP', label: '日本 (JP)' },
  { value: 'KR', label: '韩国 (KR)' },
  { value: 'DE', label: '德国 (DE)' },
  { value: 'AU', label: '澳大利亚 (AU)' },
  { value: 'FR', label: '法国 (FR)' },
  { value: 'GB', label: '英国 (GB)' },
  { value: 'TH', label: '泰国 (TH)' },
  { value: 'VN', label: '越南 (VN)' },
  { value: 'BR', label: '巴西 (BR)' },
]

onMounted(async () => {
  await loadHscodes('')
})

async function loadHscodes(q) {
  try {
    const res = await searchHscodes(q)
    hsOptions.value = res.data.map((h) => ({
      value: h.code,
      label: `${h.code} · ${h.description} (${h.category})`,
      raw: h,
    }))
  } catch (e) {
    ElMessage.error('加载 HS 编码失败')
  }
}

async function doCalc() {
  if (!selectedHs.value) {
    ElMessage.warning('请选择 HS 编码')
    return
  }
  if (!dutyValue.value || dutyValue.value <= 0) {
    ElMessage.warning('请输入有效的完税价格')
    return
  }
  loading.value = true
  try {
    result.value = await calculateTariff({
      hscode: selectedHs.value,
      duty_value: dutyValue.value,
      origin_country: originCountry.value,
    })
  } catch (e) {
    ElMessage.error('计算失败：' + (e.response?.data?.error || e.message))
  } finally {
    loading.value = false
  }
}

function pct(r) {
  return (r * 100).toFixed(r === 0 ? 0 : (r < 0.1 ? 1 : 0)) + '%'
}
function money(n) {
  return '¥' + Number(n || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
</script>

<template>
  <div>
    <h2 class="page-title">进口关税计算</h2>
    <p class="page-desc">基于中国海关综合税计算公式（关税 + 消费税 + 增值税），税率仅供参考，实际以海关核定为准</p>

    <el-card shadow="never">
      <el-form label-position="top">
        <el-form-item label="HS 编码（商品编码）">
          <el-select
            v-model="selectedHs"
            filterable
            remote
            :remote-method="loadHscodes"
            placeholder="搜索商品名称或 HS 编码"
            style="width: 100%"
          >
            <el-option v-for="o in hsOptions" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </el-form-item>

        <el-row :gutter="16">
          <el-col :xs="24" :sm="12">
            <el-form-item label="CIF 完税价格（人民币 ¥）">
              <el-input-number v-model="dutyValue" :min="0" :step="1000" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="原产国 / 地区">
              <el-select v-model="originCountry" filterable style="width: 100%">
                <el-option v-for="o in originOptions" :key="o.value" :label="o.label" :value="o.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-button type="primary" :loading="loading" @click="doCalc">
          <el-icon><Calculator /></el-icon>&nbsp;计算关税
        </el-button>
      </el-form>
    </el-card>

    <el-card v-if="result" shadow="never" class="result-card">
      <template #header>
        <div class="result-header">
          <span>{{ result.description }}</span>
          <el-tag size="small" type="info">{{ result.category }}</el-tag>
          <el-tag size="small">{{ result.hscode }}</el-tag>
        </div>
      </template>

      <el-row :gutter="16">
        <el-col :xs="24" :sm="8">
          <div class="stat-box">
            <div class="stat-label">关税 (Duty {{ pct(result.duty_rate) }})</div>
            <div class="stat-value">{{ money(result.duty) }}</div>
          </div>
        </el-col>
        <el-col :xs="24" :sm="8">
          <div class="stat-box">
            <div class="stat-label">消费税 ({{ pct(result.consumption_tax_rate) }})</div>
            <div class="stat-value">{{ money(result.consumption_tax) }}</div>
          </div>
        </el-col>
        <el-col :xs="24" :sm="8">
          <div class="stat-box">
            <div class="stat-label">增值税 (VAT {{ pct(result.vat_rate) }})</div>
            <div class="stat-value">{{ money(result.vat) }}</div>
          </div>
        </el-col>
      </el-row>

      <el-divider />

      <el-descriptions :column="1" border size="small">
        <el-descriptions-item label="完税价格 (CIF)">{{ money(result.duty_value) }}</el-descriptions-item>
        <el-descriptions-item label="综合税合计">
          <span class="total-tax">{{ money(result.total_tax) }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="含税总成本">{{ money(result.total_cost) }}</el-descriptions-item>
        <el-descriptions-item label="适用税率">最惠国 (MFN)，原产国 {{ result.origin_country || '-' }}</el-descriptions-item>
        <el-descriptions-item v-if="result.note" label="备注">{{ result.note }}</el-descriptions-item>
      </el-descriptions>

      <el-alert type="info" :closable="false" class="formula-alert">
        <template #title>
          <span class="formula-text">{{ result.formula }}</span>
        </template>
      </el-alert>
    </el-card>
  </div>
</template>

<style scoped>
.result-card {
  margin-top: 16px;
}
.result-header {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-weight: 600;
}
.stat-box {
  background: #f5f7fa;
  border-radius: 8px;
  padding: 16px;
  text-align: center;
  margin-bottom: 12px;
}
.stat-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 6px;
}
.stat-value {
  font-size: 20px;
  font-weight: 700;
  color: #303133;
}
.total-tax {
  font-size: 18px;
  font-weight: 700;
  color: #f56c6c;
}
.formula-alert {
  margin-top: 16px;
}
.formula-text {
  font-family: monospace;
  font-size: 12px;
}
</style>
