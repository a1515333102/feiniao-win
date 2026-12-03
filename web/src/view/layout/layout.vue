<template>
  <div class="common-layout">
    <el-container>
      <el-aside :class="is折叠?'el-aside2 侧边栏菜单':'el-aside1 侧边栏菜单'" :width="is折叠?is移动端()?'0px':'60px':'256px'" :style="is移动端()?'':'overflow: hidden; //消除侧边栏' " >
        <!--左侧侧边栏-->
        <logoBar :is折叠="is折叠"></logoBar>
        <MenuBar :is折叠="is折叠"></MenuBar>
      </el-aside>
      <el-container>

        <el-header>
          <!--头部导航-->
          <div class="ele-admin-header-tool-item" @click="on折叠被点击">
            <el-icon style="font-size: 18px ; left: 0;padding: 15px 10px;">
              <component :is="is折叠?'Expand':'Fold'"></component>
            </el-icon>
          </div>

          <HeaderBar></HeaderBar>
          <div style="margin-left: auto; display: flex; align-items: center;">
            <GlobalSearch></GlobalSearch>
            <Userinfo></Userinfo>
          </div>

        </el-header>
        <el-main>
          <!--主体内容-->
          <tabs>

          </tabs>
          <AppMain></AppMain>
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>


<script setup lang="ts">
import logoBar from "@/view/layout/components/logoBar/logo.vue"
import MenuBar from "@/view/layout/components/MenuBar/index.vue"
//引入图标  展开 折叠
import {Expand, Fold} from "@element-plus/icons-vue"
import {onMounted, onUnmounted, ref} from "vue";
import {is移动端} from "@/utils/utils";
import AppMain from "@/view/layout/components/AppMain/AppMain.vue";
import HeaderBar from "@/view/layout/components/headerBar/headerBar.vue";
import tabs from "@/view/layout/components/TabBar/TabBar.vue";
import Userinfo from "@/view/layout/components/用户名下拉菜单/用户名下拉菜单.vue";
import GlobalSearch from "@/view/layout/components/全局搜索/全局搜索.vue";
import {triggerGlobalResize} from "@/composables/useTableHeight";

const is折叠 = ref<boolean>(false);

const on折叠被点击 = () => {
  is折叠.value = !is折叠.value
  triggerGlobalResize() // 直接调用全局方法
}


// 窄视口也要收起侧栏：仅靠 UA 判断会漏掉"桌面浏览器窄窗口"这种场景，
// 那种情况下 256px 的侧栏会把内容区压到一百多像素，页面直接崩版。
const 应折叠 = () => is移动端() || window.innerWidth < 1100

// 先定义再注册：onMounted 里引用，不能是后置的 const
const on视口变化 = () => {
  is折叠.value = 应折叠()
}

onMounted(()=>{
  // 桌面端默认展开（中文菜单必须看得见标签），移动端与窄窗口默认收起
  is折叠.value = 应折叠()

  // 窗口缩放跨过断点时同步一次，避免手动展开后拖窄窗口仍占着空间
  window.addEventListener('resize', on视口变化, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('resize', on视口变化)
})

</script>

<style scoped lang="scss">
/* 外壳：深墨侧栏 + 暖白内容区，靠 1px 暖线分层，不用重阴影 */
.common-layout {
  height: 100%;
}

.el-container {
  height: 100%;
}

.el-header {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  height: 56px;
  padding: 0 16px 0 0;
  background: #fff;
  border-bottom: 1px solid var(--ky-line);
  color: var(--ky-text);
  overflow: hidden;

  .ele-admin-header-tool-item {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 48px;
    height: 56px;
    cursor: pointer;
    color: var(--ky-text-3);
    border-right: 1px solid var(--ky-line);
    transition: color 150ms var(--ky-ease-out),
      background-color 150ms var(--ky-ease-out);

    &:hover {
      color: var(--ky-accent-deep);
      background: var(--ky-accent-soft);
    }

    .el-icon {
      font-size: 18px;
      padding: 0 !important;
    }
  }
}

/* 侧栏：近黑底 + 极淡竖向渐变，避免死板的纯色块 */
.el-aside1 {
  background: linear-gradient(180deg, #161c21 0%, #12171b 55%, #10151a 100%);
  border-right: 1px solid #0b0f12;
  transition: width 220ms var(--ky-ease-out);
}
.el-aside2 {
  background: linear-gradient(180deg, #161c21 0%, #12171b 100%);
  border-right: 1px solid #0b0f12;
  transition: width 220ms var(--ky-ease-out);
}

.侧边栏菜单 {
  position: relative;

  /* 顶部一条琥珀细线，仪表盘的“通电”感 */
  &::before {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 1px;
    background: linear-gradient(
      90deg,
      transparent,
      rgba(196, 130, 14, 0.55),
      transparent
    );
    z-index: 2;
    pointer-events: none;
  }
}

.el-main {
  display: flex;
  flex-direction: column;
  padding: 0;
  background-color: var(--ky-paper);
  /* 极淡网格：让大面积留白不显得空 */
  background-image: linear-gradient(
      to right,
      rgba(27, 32, 36, 0.028) 1px,
      transparent 1px
    ),
    linear-gradient(to bottom, rgba(27, 32, 36, 0.028) 1px, transparent 1px);
  background-size: 32px 32px;
  overflow: hidden;
}

.el-menu {
  background-color: transparent;
}
</style>
