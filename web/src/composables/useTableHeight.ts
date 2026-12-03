import { ref, onMounted, onBeforeUnmount, nextTick, watch, type ComponentPublicInstance } from 'vue'
//自动导出表格实例,并且监听全局触发信号,自适应 浏览器窗口大小
//使用方法 将下方两行,在需要使用的地方引入即可 tableRef 为表格实例,tableHeight为表格高度, updateTableHeight方法为主动更新表格高度
// import {useTableHeight} from "@/composables/useTableHeight";
// const { tableRef, tableHeight, updateTableHeight } = useTableHeight()
// 全局状态管理
const globalResizeTrigger = ref(0)
let observers = new Set<() => void>()

// 暴露全局触发方法
export const triggerGlobalResize = () => {
    globalResizeTrigger.value++
    observers.forEach(cb => cb())
}

/**
 * 表格可用高度 = 滚动容器可视高度 - 表格顶部偏移 - 表格下方内容（分页条等）实际高度 - 底部留白
 *
 * 以前是 window.innerHeight - el.offsetTop - 固定数字(85)，而 85 里混着分页条(约 39)、
 * 页面 padding 和随手留的余量。各页分页区高度并不一致，于是有的页底部空一大块、有的又把分页挤出去。
 * 这里改成实测：分页条自己量，页面不用再猜数字。
 */
export function useTableHeight(offset = 0) {
    const tableHeight = ref(0)
    const tableRef = ref<ComponentPublicInstance>()
    let 重算定时器: ReturnType<typeof setTimeout> | null = null

    const 计算一次 = () => {
        const el = tableRef.value?.$el as HTMLElement | undefined
        if (!el || !el.isConnected) return

        // 以滚动容器的 clientHeight 为基准：它不受内容高度影响，
        // 表格用 :height 撑开父容器时也不会出现「算得越大、撑得越大」的循环
        const host = el.closest('.app-main') as HTMLElement | null
        const hostH = host ? host.clientHeight : window.innerHeight
        const hostRect = host ? host.getBoundingClientRect() : null
        const scrollTop = host ? host.scrollTop : window.scrollY
        // 表格顶部在容器内容坐标里的位置（加回滚动量，避免滚动后被算成负数）
        const elTop = el.getBoundingClientRect().top - (hostRect ? hostRect.top : 0) + scrollTop

        // 表格之后还有分页条、统计说明之类，按真实占位扣掉
        let below = 0
        let sib = el.nextElementSibling as HTMLElement | null
        while (sib) {
            const cs = getComputedStyle(sib)
            if (cs.display !== 'none' && cs.position !== 'absolute' && cs.position !== 'fixed') {
                below += sib.offsetHeight + (parseFloat(cs.marginTop) || 0) + (parseFloat(cs.marginBottom) || 0)
            }
            sib = sib.nextElementSibling as HTMLElement | null
        }
        // 沿途容器的下内边距与下外边距都算占位，否则页面会多出一条纵向滚动
        let p = el.parentElement
        while (p && p !== host) {
            const cs = getComputedStyle(p)
            below += (parseFloat(cs.paddingBottom) || 0) + (parseFloat(cs.marginBottom) || 0)
            p = p.parentElement
        }

        // 兜底：表格用 :height 撑开父容器时可能越算越大，钳在容器高度以内
        const 上限 = Math.max(200, hostH - 40)
        tableHeight.value = Math.min(上限, Math.max(200, Math.round(hostH - elTop - below - offset)))
    }

    const updateHeight = () => {
        nextTick(() => {
            计算一次()
            // 首屏分页条可能晚于表格渲染，稍后再量一次，避免高度少算
            if (重算定时器) clearTimeout(重算定时器)
            重算定时器 = setTimeout(() => {
                计算一次()
                重算定时器 = null
            }, 350)
        })
    }

    // 组件内生命周期管理
    onMounted(() => {
        const handler = () => updateHeight()
        window.addEventListener('resize', handler)
        observers.add(updateHeight)

        // 初始化时立即执行
        updateHeight()

        // 组件卸载时清理
        onBeforeUnmount(() => {
            window.removeEventListener('resize', handler)
            observers.delete(updateHeight)
            if (重算定时器) {
                clearTimeout(重算定时器)
                重算定时器 = null
            }
        })
    })

    // 监听全局触发信号
    watch(globalResizeTrigger, updateHeight)

    return {
        tableRef,
        tableHeight,
        updateTableHeight: updateHeight
    }
}
