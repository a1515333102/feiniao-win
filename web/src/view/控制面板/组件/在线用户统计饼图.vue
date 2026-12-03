<template>
  <div class="dashboard-line-box"       style="width: 100%;min-height: 360px;position:relative">
    <div
        ref="echart"
        class="dashboard-line"
    />
  </div>
</template>
<script setup>
import * as echarts from 'echarts'
import {nextTick, onMounted, onUnmounted, ref, shallowRef} from 'vue'
import {is移动端} from "@/utils/utils";
import { get图表在线用户统计} from "@/api/分析页Api";
import {NewWebApiToken} from "@/api/在线用户api.js";
import {ElMessage} from "element-plus";
// import 'echarts/theme/macarons'

const chart = shallowRef(null)
const echart = ref(null)
const initChart = () => {
  chart.value = echarts.init(echart.value /* 'macarons' */)
  setOptions([
    {value: 1048, name: '测试应用1'},
    {value: 735, name: '测试应用2'},
    {value: 580, name: '测试应用3'},
    {value: 484, name: '测试应用4'},
    {value: 300, name: '测试应用5'},
  ])
}
const setOptions = (data) => {
  let 图数据 = {
    // 品牌色板：琥珀主色 + 墨灰层次，避免 ECharts 默认彩色
    color: ['#c4820e', '#e2c187', '#1b2024', '#4a5259', '#8b8880', '#f0dcb2'],
    // 标题由页面级 chart__head 承担，图内不再重复
    legend: {
      top: 'bottom'
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        // Use axis to trigger tooltip
        type: 'shadow' // 'shadow' as default; can also be 'line' or 'shadow'
      },
    },
    toolbox: {
      show: true,
      feature: {
        mark: {show: true},
        dataView: {show: false, readOnly: true},
        restore: {show: false},
        saveAsImage: {show: true}
      }
    },
    series: [
      {
        // series.name 在 roseType 环形图里会渲染到环心，置空避免多出一圈文字
        name: '',
        type: 'pie',
        /* 百分比半径：小容器下自动收小，不会顶出边界 */
        radius: ['20%', '54%'],
        /* 圆心略上移，给底部图例留位置 */
        center: ['50%', '45%'],
        roseType: 'area',
        itemStyle: {
          borderRadius: 2
        },
        /* label 与 labelLine 必须放在 series 内，放顶层不生效 */
        label: {
          position: 'inside',
          fontSize: 11,
          color: '#ffffff',
          lineHeight: 13,
          // 浅色扇区（如 10% 的浅灰）上白字对比不足，加一层深描边兜底
          textBorderColor: 'rgba(18,23,27,0.55)',
          textBorderWidth: 2,
          // 细扇区不显示，避免文字互相压
          formatter(param) {
            return param.percent >= 8 ? param.percent.toFixed(0) + '%' : '';
          }
        },
        // length/length2 归零才能彻底不画引导线
        labelLine: { show: false, length: 0, length2: 0 },
        emphasis: {
          label: { fontSize: 11, fontWeight: 600 }
        },
        data: data
      }
    ]
  };

  // notMerge=true 整体替换，避免上一次的 title/graphic 残留叠加到新图上
  chart.value.setOption({ ...图数据, graphic: [] }, true)
}

onMounted(async () => {
  await nextTick()
  initChart()
  开始观察图表尺寸()
  let 返回;
  返回 = await get图表在线用户统计()
  console.log(返回)

  // 真实接口 data 是 [{name,value}]；mock 或异常可能返回对象，统一用"是否有可绘制项"判断
  const 可绘制 = Array.isArray(返回.data)
    ? 返回.data.length > 0
    : !!(返回.data && typeof 返回.data === 'object' && Object.keys(返回.data).length > 0 && 返回.data.name !== undefined)
  if (返回.code === 10000 && 可绘制) {
    setOptions(返回.data)
  } else {
    显示空状态()
  }
})

/* 无数据时的占位：只画一圈极淡虚线，不写任何文字
   圆心上放文案会和环心的百分比标签抢位置，也破坏版面的克制感，
   用一条 1px 虚线的空环表达"这里还没有数据"就够了。 */
const 显示空状态 = () => {
  chart.value?.setOption(
    {
      // 清掉上一次可能残留的标题与图形
      title: { show: false },
      graphic: [],
      legend: { show: false },
      series: [
        {
          type: 'pie',
          radius: ['40%', '54%'],
          center: ['50%', '45%'],
          silent: true,
          label: { show: false },
          labelLine: { show: false },
          // 透明填充 + 虚线描边，只留轮廓
          itemStyle: {
            color: 'transparent',
            borderColor: '#ddd4c4',
            borderWidth: 1,
            borderType: 'dashed'
          },
          data: [{ value: 1, name: '' }]
        }
      ]
    },
    true
  )
}

onUnmounted(() => {
  停止观察图表尺寸()
  if (!chart.value) {
    return
  }
  chart.value.dispose()
  chart.value = null
})
/* 容器尺寸一变就重绘：折叠侧栏、切标签、窗口缩放都能跟上，且不再抢 window.onresize */
let 图表尺寸观察器 = null
const 开始观察图表尺寸 = () => {
  if (!chart.value || 图表尺寸观察器) return
  const 容器 = chart.value.getDom()
  图表尺寸观察器 = new ResizeObserver(() => {
    if (chart.value && 容器.clientWidth > 0) {
      chart.value.resize()
    }
  })
  图表尺寸观察器.observe(容器)
}
const 停止观察图表尺寸 = () => {
  图表尺寸观察器?.disconnect()
  图表尺寸观察器 = null
}
</script>
<style lang="scss" scoped>
.dashboard-line-box {
  .dashboard-line {
    /* 透明底：图表直接坐在页面纸面上，不要自成一块白卡片 */
    background-color: transparent;
    height: 360px;
    width: 100%;
  }

  .dashboard-line-title {
    font-weight: 600;
    margin-bottom: 12px;
  }
}
</style>
