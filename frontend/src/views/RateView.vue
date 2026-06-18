<script setup>
import { ref, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { getLatestRates, convertCurrency, getCurrencies } from '../api'

const currencies = ref({})
const fromCurrency = ref('USD')
const toCurrency = ref('CNY')
const amount = ref(100)
const loading = ref(false)

const latestRate = ref(null)
const convertResult = ref(null)

const popularPairs = [
  { from: 'USD', to: 'CNY' },
  { from: 'EUR', to: 'CNY' },
  { from: 'CNY', to: 'JPY' },
  { from: 'GBP', to: 'CNY' },
]
const popularRates = ref([])

const currencyOptions = ref([])

onMounted(async () => {
  loading.value = true
  try {
    currencies.value = await getCurrencies()
    currencyOptions.value = Object.keys(currencies.value).map((code) => ({
      value: code,
      label: `${code} — ${currencies.value[code]}`,
    }))
    await refreshAll()
  } catch (e) {
    ElMessage.error('加载货币列表失败：' + (e.message || '网络错误'))
  } finally {
    loading.value = false
  }
})

async function doConvert() {
  if (!amount.value || amount.value <= 0) {
    ElMessage.warning('请输入有效金额')
    return
  }
  loading.value = true
  try {
    convertResult.value = await convertCurrency(fromCurrency.value, toCurrency.value, amount.value)
  } catch (e) {
    ElMessage.error('换算失败：' + (e.response?.data?.error || e.message))
  } finally {
    loading.value = false
  }
}

async function refreshLatest() {
  try {
    latestRate.value = await getLatestRates(fromCurrency.value, toCurrency.value)
  } catch (e) {
    // non-fatal; convert still works
  }
}

async function refreshPopular() {
  popularRates.value = []
  for (const p of popularPairs) {
    try {
      const r = await getLatestRates(p.from, p.to)
      const rate = r.rates[p.to]
      popularRates.value.push({ ...p, rate, date: r.date })
    } catch (e) {
      popularRates.value.push({ ...p, rate: null, date: null })
    }
  }
}

async function refreshAll() {
  await Promise.all([refreshLatest(), doConvert(), refreshPopular()])
}

function swap() {
  const t = fromCurrency.value
  fromCurrency.value = toCurrency.value
  toCurrency.value = t
}

function fmt(n, digits = 4) {
  if (n === null || n === undefined) return '-'
  return Number(n).toLocaleString('zh-CN', { minimumFractionDigits: digits, maximumFractionDigits: digits })
}

// Any change to the inputs should refresh both the displayed rate and the
// conversion result, so the page stays consistent without requiring the user
// to click "换算" again.
watch([fromCurrency, toCurrency, amount], () => {
  refreshLatest()
  doConvert()
})
</script>

<template>
  <div>
    <h2 class="page-title">汇率换算</h2>
    <p class="page-desc">实时货币汇率换算，数据来源 European Central Bank (经 Frankfurter API)</p>

    <el-card shadow="never">
      <el-row :gutter="16" align="middle">
        <el-col :xs="24" :sm="7">
          <label class="field-label">源货币</label>
          <el-select v-model="fromCurrency" filterable placeholder="选择源货币" style="width: 100%">
            <el-option v-for="c in currencyOptions" :key="c.value" :label="c.label" :value="c.value" />
          </el-select>
        </el-col>
        <el-col :xs="24" :sm="2" class="swap-col">
          <el-button circle @click="swap" :icon="'Sort'" title="交换" />
        </el-col>
        <el-col :xs="24" :sm="7">
          <label class="field-label">目标货币</label>
          <el-select v-model="toCurrency" filterable placeholder="选择目标货币" style="width: 100%">
            <el-option v-for="c in currencyOptions" :key="c.value" :label="c.label" :value="c.value" />
          </el-select>
        </el-col>
        <el-col :xs="24" :sm="8">
          <label class="field-label">金额</label>
          <el-input-number v-model="amount" :min="0" :precision="2" :step="100" style="width: 100%" />
        </el-col>
      </el-row>

      <div style="margin-top: 20px">
        <el-button type="primary" :loading="loading" @click="doConvert">
          <el-icon><Refresh /></el-icon>&nbsp;换算
        </el-button>
      </div>
    </el-card>

    <el-card v-if="convertResult" shadow="never" class="result-card">
      <div class="result-main">
        <span class="amount-big">{{ fmt(convertResult.amount, 2) }}</span>
        <span class="ccy">{{ convertResult.from }}</span>
        <el-icon class="arrow"><ArrowRight /></el-icon>
        <span class="amount-big result-value">{{ fmt(convertResult.converted, 2) }}</span>
        <span class="ccy">{{ convertResult.to }}</span>
      </div>
      <el-divider />
      <el-descriptions :column="2" border size="small">
        <el-descriptions-item label="汇率">1 {{ convertResult.from }} = {{ fmt(convertResult.rate) }} {{ convertResult.to }}</el-descriptions-item>
        <el-descriptions-item label="更新日期">{{ convertResult.date }}</el-descriptions-item>
      </el-descriptions>
    </el-card>

    <h3 class="section-title">常用汇率</h3>
    <el-row :gutter="12">
      <el-col v-for="p in popularRates" :key="p.from + p.to" :xs="12" :sm="6">
        <el-card shadow="hover" class="pair-card">
          <div class="pair">{{ p.from }}/{{ p.to }}</div>
          <div class="pair-rate">{{ p.rate ? fmt(p.rate) : '--' }}</div>
          <div class="pair-date">{{ p.date || '' }}</div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped>
.field-label {
  display: block;
  font-size: 12px;
  color: #909399;
  margin-bottom: 6px;
}
.swap-col {
  text-align: center;
  padding-top: 22px;
}
.result-card {
  margin-top: 16px;
}
.result-main {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.amount-big {
  font-size: 28px;
  font-weight: 700;
  color: #303133;
}
.result-value {
  color: #409eff;
}
.ccy {
  font-size: 16px;
  color: #606266;
}
.arrow {
  font-size: 20px;
  color: #c0c4cc;
}
.section-title {
  font-size: 16px;
  margin: 28px 0 12px;
}
.pair-card {
  text-align: center;
  margin-bottom: 12px;
}
.pair {
  font-size: 13px;
  color: #909399;
}
.pair-rate {
  font-size: 20px;
  font-weight: 600;
  color: #409eff;
  margin: 4px 0;
}
.pair-date {
  font-size: 11px;
  color: #c0c4cc;
}
</style>
