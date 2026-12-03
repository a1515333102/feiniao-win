<template>
  <div class="dashboard-page">

    <!-- ============ 页头：报纸刊头式的左标题右刊期 ============ -->
    <header class="dash-head">
      <div class="dash-head__lead">
        <p class="dash-kicker">
          <i class="dash-kicker__rule"></i>
          OPERATIONS&nbsp;OVERVIEW
          <span class="dash-kicker__cn">运营总览</span>
        </p>
        <h1 class="dash-title">仪表台</h1>
      </div>

      <div class="dash-head__aside">
        <p class="dash-date">{{ 今日 }}</p>
        <p class="dash-live">
          <span class="dash-live__dot"></span>实时数据
        </p>
      </div>
    </header>

    <!-- ============ 行情带：四个关键数字，竖线分隔，无卡片无图标 ============ -->
    <section class="tape" aria-label="关键指标">
      <div class="tape__cell" v-for="(card, index) in statCards" :key="index">
        <p class="tape__label">{{ card.label }}</p>

        <p class="tape__value">
          <span v-if="card.loading" class="tape__pending">——</span>
          <template v-else>{{ card.value }}</template>
        </p>

        <p v-if="card.subLabel" class="tape__note">
          <span>{{ card.subLabel }}</span>
          <b>{{ card.loading ? '-' : card.sub }}</b>
        </p>
      </div>
    </section>

    <!-- ============ 环比：报纸数据表，不用卡片 ============ -->
    <section class="section" aria-labelledby="cmp-cap">
      <div class="section__head">
        <h2 class="section__title" id="cmp-cap">周期对比</h2>
        <span class="section__meta">PERIOD&nbsp;COMPARISON</span>
      </div>

      <div class="cmp">
        <article class="cmp__block" v-for="(card, ci) in compareCards" :key="'cmp' + ci">
          <h3 class="cmp__caption">{{ card.title }}</h3>

          <div class="ledger__scroll">
          <table class="ledger">
            <thead>
              <tr>
                <th scope="col">指标</th>
                <th scope="col" class="is-num">本期</th>
                <th scope="col" class="is-num">上{{ card.unit }}</th>
                <th scope="col" class="is-num">环比</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="metric in card.metrics" :key="metric.label">
                <th scope="row">{{ metric.label }}</th>
                <td class="is-num">{{ metric.loading ? '——' : metric.current }}</td>
                <td class="is-num is-dim">{{ metric.loading ? '——' : metric.previous }}</td>
                <td class="is-num">
                  <span
                    v-if="!metric.loading"
                    class="trend"
                    :class="metric.trendClass"
                  >
                    <span class="trend__arrow" aria-hidden="true">{{ trendArrow(metric.trend) }}</span>
                    {{ metric.trendText }}
                  </span>
                  <span v-else class="trend trend--pending">——</span>
                </td>
              </tr>
            </tbody>
          </table>
          </div>
        </article>
      </div>
    </section>

    <!-- ============ 卡号月度汇总：单行全宽表 ============ -->
    <section class="section" aria-labelledby="ka-cap">
      <div class="section__head">
        <h2 class="section__title" id="ka-cap">卡号月度汇总</h2>
        <span class="section__meta">每月 1 日 00:00 为结算切点</span>
      </div>

      <div class="ledger__scroll">
      <table class="ledger ledger--wide">
        <thead>
          <tr>
            <th scope="col">指标</th>
            <th scope="col" class="is-num">本月</th>
            <th scope="col" class="is-num">上月</th>
            <th scope="col" class="is-num">环比</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="metric in kaSummary" :key="metric.label">
            <th scope="row">{{ metric.label }}</th>
            <td class="is-num">{{ metric.loading ? '——' : metric.current }}</td>
            <td class="is-num is-dim">{{ metric.loading ? '——' : metric.previous }}</td>
            <td class="is-num">
              <span v-if="!metric.loading" class="trend" :class="metric.trendClass">
                <span class="trend__arrow" aria-hidden="true">{{ trendArrow(metric.trend) }}</span>
                {{ metric.trendText }}
              </span>
              <span v-else class="trend trend--pending">——</span>
            </td>
          </tr>
        </tbody>
      </table>
      </div>
    </section>

    <!-- ============ 图表：带编号的插图区 ============ -->
    <section class="charts" aria-label="图表">
      <article class="chart chart--main">
        <header class="chart__head">
          <span class="chart__no">§ 01</span>
          <h2 class="chart__title">用户统计趋势</h2>
          <!-- 单位切换控件由图表组件自带，悬在本行右端，此处不再重复说明 -->
        </header>
        <div class="chart__body">
          <Echarts用户统计 />
        </div>
      </article>

      <article class="chart chart--side">
        <header class="chart__head">
          <span class="chart__no">§ 02</span>
          <h2 class="chart__title">在线用户分布</h2>
          <span class="chart__unit">按应用</span>
        </header>
        <div class="chart__body">
          <Echarts在线统计 />
        </div>
      </article>
    </section>

  </div>
</template>

<script setup>
import Echarts用户统计 from './组件/用户账号统计统计折线.vue'
import Echarts在线统计 from './组件/在线用户统计饼图.vue'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { GetLinkUserList } from '@/api/在线用户api.js'
import { GetUserList } from '@/api/用户信息api.js'
import { get图表用户账号统计 } from '@/api/分析页Api.js'
import { get图表卡号月度汇总 } from '@/api/分析页Api.js'
import { get图表仪表台汇总 } from '@/api/分析页Api.js'

const router = useRouter()

// 页头日期：等宽字体显示，纯展示用，不影响任何数据逻辑
const 今日 = new Date().toLocaleDateString('zh-CN', {
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  weekday: 'long',
})

const statCards = ref([
  {
    label: '在线用户',
    value: 0,
    subLabel: '',
    sub: '',
    icon: 'Monitor',
    color: '#c4820e',
    bg: 'rgba(196, 130, 14, 0.1)',
    loading: true,
    api: () => GetLinkUserList({ Page: 0, Size: 1,Type:2,Status:1,Tourist:1,Keywords:"",AppId:0 }),
  },
  {
    label: '注册用户',
    value: 0,
    subLabel: '',
    sub: '',
    icon: 'User',
    color: '#2f7a55',
    bg: 'rgba(103, 194, 58, 0.1)',
    loading: true,
    api: () => GetUserList({ Page: 0, Size: 1 }),
  },
  {
    label: '卡号总数',
    value: 0,
    subLabel: '未使用',
    sub: '',
    icon: 'Tickets',
    color: '#c4820e',
    bg: 'rgba(230, 162, 60, 0.1)',
    loading: true,
  },
  {
    label: '本月充值总额',
    value: 0,
    subLabel: '上月总额',
    sub: '',
    icon: 'Wallet',
    color: '#c0392b',
    bg: 'rgba(245, 108, 108, 0.1)',
    loading: true,
  },
])

const toolCards = ref([
  { label: '在线用户', icon: 'Monitor', name: '在线用户', color: '#c4820e', bg: 'rgba(196, 130, 14, 0.1)' },
  { label: '应用列表', icon: 'SwitchFilled', name: '应用列表', color: '#2f7a55', bg: 'rgba(103, 194, 58, 0.1)' },
  { label: '用户消息', icon: 'ChatLineSquare', name: '用户消息', color: '#b37feb', bg: 'rgba(179, 127, 235, 0.1)' },
  { label: '卡号列表', icon: 'Tickets', name: '卡号列表', color: '#c4820e', bg: 'rgba(230, 162, 60, 0.1)' },
  { label: '充值订单', icon: 'Wallet', name: '支付充值订单', color: '#c0392b', bg: 'rgba(245, 108, 108, 0.1)' },
])

// 周/月对比卡片
const compareCards = ref([
  {
    title: '近一周对比',
    unit: '周',
    metrics: [
      { label: '注册数量', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
      { label: '登录数量', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
    ],
  },
  {
    title: '近一月对比',
    unit: '月',
    metrics: [
      { label: '注册数量', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
      { label: '登录数量', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
    ],
  },
])

// 卡号月度汇总
const kaSummary = ref([
  { label: '本月制卡', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
  { label: '本月卡号使用', current: 0, previous: 0, trend: 0, trendText: '0%', trendClass: '', loading: true },
])

// 环比箭头：模板里不能写比较运算符，收敛到一个函数
const trendArrow = (trend) => (trend > 0 ? '▲' : trend < 0 ? '▼' : '—')

const toTarget = (name) => {
  router.push({ name })
}

const loadStatData = async () => {
  // 在线用户、注册用户 通过分页接口获取 total
  for (let i = 0; i < 2; i++) {
    const card = statCards.value[i]
    try {
      const res = await card.api()
      if (res && res.code === 10000) {
        const total = res.data?.total ?? res.data?.Total ?? res.data?.count ?? 0
        card.value = typeof total === 'number' ? total.toLocaleString() : '0'
      } else {
        card.value = '0'
      }
    } catch {
      card.value = '0'
    } finally {
      card.loading = false
    }
  }

  // 卡号总数 + 本月充值总额 通过汇总接口获取
  const kaCard = statCards.value[2]
  const payCard = statCards.value[3]
  try {
    const res = await get图表仪表台汇总({})
    if (res && res.code === 10000) {
      const d = res.data
      kaCard.value = (d['卡号总数'] ?? 0).toLocaleString()
      kaCard.sub = (d['卡号未使用'] ?? 0).toLocaleString()

      const 本月 = d['本月充值总额'] ?? 0
      const 上月 = d['上月充值总额'] ?? 0
      payCard.value = '¥' + Number(本月).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
      payCard.sub = '¥' + Number(上月).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    } else {
      kaCard.value = '0'; kaCard.sub = '0'
      payCard.value = '¥0.00'; payCard.sub = '¥0.00'
    }
  } catch {
    kaCard.value = '0'; kaCard.sub = '0'
    payCard.value = '¥0.00'; payCard.sub = '¥0.00'
  } finally {
    kaCard.loading = false
    payCard.loading = false
  }
}

// 求和辅助
const sumArr = (arr) => {
  if (!Array.isArray(arr)) return 0
  return arr.reduce((s, v) => s + (typeof v === 'number' ? v : 0), 0)
}

// 计算环比趋势
const calcTrend = (current, previous) => {
  if (previous === 0) {
    return { trend: current > 0 ? 1 : 0, trendText: current > 0 ? '新增' : '0%', trendClass: current > 0 ? 'trend-up' : 'trend-flat' }
  }
  const pct = ((current - previous) / previous) * 100
  const rounded = Math.round(pct * 10) / 10
  if (rounded > 0) return { trend: 1, trendText: '+' + rounded + '%', trendClass: 'trend-up' }
  if (rounded < 0) return { trend: -1, trendText: rounded + '%', trendClass: 'trend-down' }
  return { trend: 0, trendText: '0%', trendClass: 'trend-flat' }
}

// 加载周/月对比数据
const loadCompareData = async () => {
  // 同时请求4组数据: 近一周(Type=1,Offset=0)、上一周(Type=1,Offset=-7)、近一月(Type=2,Offset=0)、上一月(Type=2,Offset=-7)
  const [周本, 周上, 月本, 月上] = await Promise.allSettled([
    get图表用户账号统计({ Type: 1, Offset: 0 }),
    get图表用户账号统计({ Type: 1, Offset: -7 }),
    get图表用户账号统计({ Type: 2, Offset: 0 }),
    get图表用户账号统计({ Type: 2, Offset: -7 }),
  ])

  const 周本数据 = 周本.status === 'fulfilled' && 周本.value?.code === 10000 ? 周本.value.data : null
  const 周上数据 = 周上.status === 'fulfilled' && 周上.value?.code === 10000 ? 周上.value.data : null
  const 月本数据 = 月本.status === 'fulfilled' && 月本.value?.code === 10000 ? 月本.value.data : null
  const 月上数据 = 月上.status === 'fulfilled' && 月上.value?.code === 10000 ? 月上.value.data : null

  // 填充近一周对比
  if (周本数据) {
    const 本注册 = sumArr(周本数据[0]?.data)
    const 本登录 = sumArr(周本数据[1]?.data)
    const 上注册 = 周上数据 ? sumArr(周上数据[0]?.data) : 0
    const 上登录 = 周上数据 ? sumArr(周上数据[1]?.data) : 0

    const m0 = compareCards.value[0].metrics[0]
    m0.current = 本注册
    m0.previous = 上注册
    const t0 = calcTrend(本注册, 上注册)
    m0.trend = t0.trend; m0.trendText = t0.trendText; m0.trendClass = t0.trendClass
    m0.loading = false

    const m1 = compareCards.value[0].metrics[1]
    m1.current = 本登录
    m1.previous = 上登录
    const t1 = calcTrend(本登录, 上登录)
    m1.trend = t1.trend; m1.trendText = t1.trendText; m1.trendClass = t1.trendClass
    m1.loading = false
  } else {
    compareCards.value[0].metrics.forEach(m => { m.loading = false; m.current = 0; m.previous = 0 })
  }

  // 填充近一月对比
  if (月本数据) {
    const 本注册 = sumArr(月本数据[0]?.data)
    const 本登录 = sumArr(月本数据[1]?.data)
    const 上注册 = 月上数据 ? sumArr(月上数据[0]?.data) : 0
    const 上登录 = 月上数据 ? sumArr(月上数据[1]?.data) : 0

    const m0 = compareCards.value[1].metrics[0]
    m0.current = 本注册
    m0.previous = 上注册
    const t0 = calcTrend(本注册, 上注册)
    m0.trend = t0.trend; m0.trendText = t0.trendText; m0.trendClass = t0.trendClass
    m0.loading = false

    const m1 = compareCards.value[1].metrics[1]
    m1.current = 本登录
    m1.previous = 上登录
    const t1 = calcTrend(本登录, 上登录)
    m1.trend = t1.trend; m1.trendText = t1.trendText; m1.trendClass = t1.trendClass
    m1.loading = false
  } else {
    compareCards.value[1].metrics.forEach(m => { m.loading = false; m.current = 0; m.previous = 0 })
  }
}

// 加载卡号月度汇总数据
const loadKaSummary = async () => {
  try {
    const res = await get图表卡号月度汇总({})
    if (res && res.code === 10000) {
      const d = res.data
      const 本月制卡 = d['本月制卡'] ?? 0
      const 上月制卡 = d['上月制卡'] ?? 0
      const 本月使用 = d['本月使用'] ?? 0
      const 上月使用 = d['上月使用'] ?? 0

      const m0 = kaSummary.value[0]
      m0.current = 本月制卡
      m0.previous = 上月制卡
      const t0 = calcTrend(本月制卡, 上月制卡)
      m0.trend = t0.trend; m0.trendText = t0.trendText; m0.trendClass = t0.trendClass
      m0.loading = false

      const m1 = kaSummary.value[1]
      m1.current = 本月使用
      m1.previous = 上月使用
      const t1 = calcTrend(本月使用, 上月使用)
      m1.trend = t1.trend; m1.trendText = t1.trendText; m1.trendClass = t1.trendClass
      m1.loading = false
    } else {
      kaSummary.value.forEach(m => { m.loading = false; m.current = 0; m.previous = 0 })
    }
  } catch {
    kaSummary.value.forEach(m => { m.loading = false; m.current = 0; m.previous = 0 })
  }
}

onMounted(() => {
  loadStatData()
  loadCompareData()
  loadKaSummary()
})
</script>

<script>
export default {
  name: 'Dashboard'
}
</script>

<style lang="scss" scoped>
/* ============================================================================
   仪表台 —— 财经报纸版
   规则：不靠卡片和阴影分层，靠发丝线与列对齐；
        数字一律等宽 tabular，右对齐成列；
        无图标装饰，信息密度靠留白与线控制。
   ========================================================================== */

.dashboard-page {
  padding: 26px clamp(16px, 2vw, 32px) 40px;
  min-height: 100%;
  background: transparent;
  /* 入场：整体淡入上移一次，不做逐元素错峰，避免仪表台显得躁 */
  animation: ky-dash-in 520ms var(--ky-ease-out) both;
}

@keyframes ky-dash-in {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}

/* ============================================================================
   页头
   ========================================================================== */
.dash-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  padding-bottom: 16px;
  border-bottom: 2px solid var(--ky-text);
}

.dash-kicker {
  display: flex;
  align-items: center;
  gap: 9px;
  margin: 0 0 8px;
  font-family: var(--ky-font-mono);
  font-size: 10px;
  letter-spacing: 0.22em;
  color: var(--ky-text-3);
}

.dash-kicker__rule {
  display: block;
  width: 22px;
  height: 1px;
  background: var(--ky-accent);
  flex-shrink: 0;
}

.dash-kicker__cn {
  padding-left: 9px;
  border-left: 1px solid var(--ky-line);
  letter-spacing: 0.14em;
  color: var(--ky-text-2);
}

.dash-title {
  margin: 0;
  font-family: var(--ky-font-serif);
  font-size: clamp(26px, 2.6vw, 34px);
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: -0.02em;
  color: var(--ky-text);
}

.dash-head__aside {
  text-align: right;
  flex-shrink: 0;
}

.dash-date {
  margin: 0 0 6px;
  font-family: var(--ky-font-mono);
  font-size: 11px;
  letter-spacing: 0.06em;
  color: var(--ky-text-3);
  font-variant-numeric: tabular-nums;
}

.dash-live {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: 11px;
  letter-spacing: 0.1em;
  color: var(--ky-text-2);
}

.dash-live__dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--ky-accent);
  box-shadow: 0 0 0 3px rgba(196, 130, 14, 0.15);
  animation: ky-pulse 2.4s ease-in-out infinite;
}

@keyframes ky-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.42;
  }
}

/* ============================================================================
   行情带：四个数字，竖线分隔，没有卡片、没有图标
   ========================================================================== */
.tape {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  margin: 0 0 4px;
  border-bottom: 1px solid var(--ky-line);
}

.tape__cell {
  padding: 20px 20px 18px 0;

  & + & {
    padding-left: 20px;
    border-left: 1px solid var(--ky-line);
  }
}

.tape__label {
  margin: 0 0 10px;
  font-size: 12px;
  letter-spacing: 0.04em;
  color: var(--ky-text-3);
}

/* 数字主体：等宽 + tabular，字号大，字距收紧 */
.tape__value {
  margin: 0;
  font-family: var(--ky-font-mono);
  font-size: clamp(22px, 2.3vw, 30px);
  font-weight: 600;
  line-height: 1.1;
  letter-spacing: -0.03em;
  color: var(--ky-text);
  font-variant-numeric: tabular-nums;
  /* 长数字不换行，溢出时缩字号而不是撑破格子 */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.tape__pending {
  color: #c9c3b6;
  font-weight: 400;
  letter-spacing: 0.06em;
}

/* 副指标：小一号，紧随数字下方，右对齐到格子右边 */
.tape__note {
  display: flex;
  align-items: baseline;
  gap: 6px;
  margin: 8px 0 0;
  font-size: 11px;
  color: var(--ky-text-3);
  letter-spacing: 0.02em;

  b {
    font-family: var(--ky-font-mono);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    color: var(--ky-text-2);
  }
}

/* ============================================================================
   区块通用
   ========================================================================== */
.section {
  margin-top: 30px;
}

.section__head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--ky-line-strong);
}

.section__title {
  margin: 0;
  font-family: var(--ky-font-serif);
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 0.01em;
  color: var(--ky-text);
}

.section__meta {
  font-family: var(--ky-font-mono);
  font-size: 10px;
  letter-spacing: 0.14em;
  color: var(--ky-text-3);
}

/* ============================================================================
   数据表：报纸式，无边框、无斑马纹，只有行间细线
   ========================================================================== */
.cmp {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0;

  /* 两个块之间一条竖线，形成左右对照的版面 */
  & > .cmp__block + .cmp__block {
    border-left: 1px solid var(--ky-line);
    padding-left: 28px;
    margin-left: 28px;
  }
}

.cmp__caption {
  margin: 16px 0 0;
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.14em;
  color: var(--ky-text-3);
  text-transform: none;
}

/* 窄屏把表格横向滚起来，而不是把列压成竖排单字 */
.ledger__scroll {
  width: 100%;
  overflow-x: auto;
  /* 滚动时露出一点阴影暗示还有内容，静止时不显示 */
  -webkit-overflow-scrolling: touch;
}

.ledger {
  width: 100%;
  min-width: 300px;
  margin-top: 2px;
  border-collapse: collapse;
  font-size: 13px;

  th,
  td {
    padding: 11px 0;
    text-align: left;
    border-bottom: 1px solid var(--ky-line-soft);
    font-weight: 400;
  }

  thead th {
    padding: 10px 0 8px;
    font-family: var(--ky-font-mono);
    font-size: 10px;
    letter-spacing: 0.12em;
    color: var(--ky-text-3);
    border-bottom: 1px solid var(--ky-line);
  }

  tbody th {
    color: var(--ky-text-2);
    letter-spacing: 0.02em;
  }

  /* 数字列：右对齐 + 等宽 tabular */
  .is-num {
    text-align: right;
    font-family: var(--ky-font-mono);
    font-variant-numeric: tabular-nums;
    color: var(--ky-text);
    padding-left: 14px;
  }

  .is-dim {
    color: var(--ky-text-3);
  }

  tbody tr:last-child th,
  tbody tr:last-child td {
    border-bottom: none;
  }
}

/* 环比标记：三角符号 + 数值，不用背景块 */
.trend {
  display: inline-flex;
  align-items: baseline;
  gap: 4px;
  font-family: var(--ky-font-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0;
  font-variant-numeric: tabular-nums;

  &__arrow {
    font-size: 9px;
    line-height: 1;
  }

  /* 红涨绿跌，符合 A 股阅读习惯 */
  &.trend-up {
    color: var(--ky-up);
  }

  &.trend-down {
    color: var(--ky-down);
  }

  &.trend-flat,
  &--pending {
    color: var(--ky-text-3);
    font-weight: 400;
  }
}

/* ============================================================================
   图表区：主图 2/3 + 副图 1/3，编号与标题同排，像书里的插图
   ========================================================================== */
.charts {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: 0;
  margin-top: 32px;
  padding-top: 18px;
  border-top: 2px solid var(--ky-text);
}

.chart {
  min-width: 0;

  & + & {
    padding-left: 28px;
    margin-left: 28px;
    border-left: 1px solid var(--ky-line);
  }

  &__head {
    display: flex;
    align-items: baseline;
    gap: 10px;
    flex-wrap: wrap;
    margin-bottom: 14px;
  }

  &__no {
    font-family: var(--ky-font-mono);
    font-size: 10px;
    letter-spacing: 0.12em;
    color: var(--ky-accent);
  }

  &__title {
    margin: 0;
    font-family: var(--ky-font-serif);
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.01em;
    color: var(--ky-text);
  }

  &__unit {
    margin-left: auto;
    font-family: var(--ky-font-mono);
    font-size: 10px;
    letter-spacing: 0.1em;
    color: var(--ky-text-3);
  }

  &__body {
    /* ECharts 容器需要明确高度，否则 ResizeObserver 拿不到稳定尺寸 */
    min-height: 268px;
  }
}

/* ============================================================================
   响应式
   1100：行情带 2×2，对比表改单列
   760 ：全部单列
   ========================================================================== */
@media (max-width: 1100px) {
  .tape {
    grid-template-columns: 1fr 1fr;
  }

  .tape__cell {
    padding: 16px 16px 14px 0;

    /* 第一行右侧不留竖线边界 */
    &:nth-child(2) {
      border-left: 1px solid var(--ky-line);
    }

    &:nth-child(3) {
      padding-left: 0;
      border-left: none;
      border-top: 1px solid var(--ky-line);
    }

    &:nth-child(4) {
      border-top: 1px solid var(--ky-line);
      border-left: 1px solid var(--ky-line);
    }
  }

  .cmp {
    grid-template-columns: 1fr;

    & > .cmp__block + .cmp__block {
      border-left: none;
      padding-left: 0;
      margin-left: 0;
      margin-top: 8px;
      border-top: 1px solid var(--ky-line);
    }
  }

  .charts {
    grid-template-columns: 1fr;
  }

  .chart + .chart {
    padding-left: 0;
    margin-left: 0;
    border-left: none;
    margin-top: 28px;
    padding-top: 22px;
    border-top: 1px solid var(--ky-line);
  }
}

@media (max-width: 760px) {
  .dashboard-page {
    padding: 18px 14px 30px;
  }

  .dash-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }

  .dash-head__aside {
    display: flex;
    align-items: center;
    gap: 14px;
    text-align: left;
  }

  .dash-date {
    margin: 0;
  }

  /* 窄屏：行情带改单列，去掉全部竖线 */
  .tape {
    grid-template-columns: 1fr;
  }

  .tape__cell {
    display: flex;
    align-items: baseline;
    gap: 12px;
    padding: 13px 0 !important;
    border-left: none !important;
    border-top: 1px solid var(--ky-line);

    &:first-child {
      border-top: none;
    }
  }

  .tape__label {
    margin: 0;
    flex-shrink: 0;
    width: 84px;
    font-size: 12px;
  }

  .tape__value {
    margin-left: auto;
    font-size: 20px;
  }

  .tape__note {
    margin: 0;
    flex-shrink: 0;
  }

  /* 小屏：只缩字号与内边距，不再压列宽，宽度不够就横向滚动 */
  .ledger {
    font-size: 12px;
    min-width: 288px;

    th,
    td {
      padding: 9px 0;
      white-space: nowrap;
    }

    thead th {
      font-size: 9px;
      letter-spacing: 0.08em;
    }

    .is-num {
      padding-left: 10px;
    }
  }

  .section {
    margin-top: 24px;
  }

  .chart__body {
    min-height: 230px;
  }
}

/* 极窄屏：环比列只在数字足够放得下时保留 */
@media (max-width: 420px) {
  .tape__note {
    display: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .dashboard-page {
    animation: none;
  }

  .dash-live__dot {
    animation: none;
  }
}
</style>
