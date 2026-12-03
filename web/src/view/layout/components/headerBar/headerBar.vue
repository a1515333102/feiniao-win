<template>
  <el-breadcrumb class="面包屑" separator="/">
    <el-breadcrumb-item v-for="面包屑 in tempString" :key="面包屑">
      <span class="最后一个" v-if="面包屑 === tempString[tempString.length - 1]">{{ 面包屑 }}</span>
      <span class="no-最后一个" v-else-if="!is移动端()">{{ 面包屑 }}</span>
    </el-breadcrumb-item>
  </el-breadcrumb>
</template>


<script setup lang='ts'>
import {RouteLocationMatched, useRoute} from "vue-router";
import {Ref, ref, watch} from "vue";
import {is移动端} from "@/utils/utils";

const Route = useRoute()
const 数组_面包屑: Ref<RouteLocationMatched[]> = ref([])
const tempString: Ref<string[]> = ref([])
const GetList = () => {
  console.log("数据变化了")
  数组_面包屑.value = Route.matched
  tempString.value = 数组_面包屑.value[数组_面包屑.value.length - 1].path.split("/")

  //数组_面包屑.value = temproute[temproute.length-1].path.split("/")

  console.log(tempString.value)

}
GetList()
watch(() => Route.path, () => {
      GetList()
    }
)

</script>

<style lang="scss" scoped>

.面包屑 {
  display: flex;
  align-items: center;
  /* 窄屏下不允许折行，否则"控制面板"会被挤成竖排单字 */
  flex-wrap: nowrap;
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  font-size: 14px;
  letter-spacing: 0.01em;
  padding-left: 16px;

  :deep(.el-breadcrumb__item) {
    flex-shrink: 0;
    white-space: nowrap;
  }

  /* 只让最后一级在极窄时省略，前面各级保留完整 */
  :deep(.el-breadcrumb__item:last-child) {
    flex-shrink: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  :deep(.el-breadcrumb__separator) {
    color: #c9c3b6;
    margin: 0 8px;
    font-weight: 400;
  }
}

.no-最后一个 {
  color: var(--ky-text-3);
  font-weight: 400;
}

/* 当前页：重字重 + 负字距，作为视觉焦点 */
.最后一个 {
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--ky-text);
  position: relative;
  padding-bottom: 2px;

  &::after {
    content: "";
    position: absolute;
    left: 0;
    right: 0;
    bottom: -1px;
    height: 1px;
    background: var(--ky-accent);
    opacity: 0.55;
  }
}


/* 窄屏：只保留当前页，其余隐藏，避免挤成一列 */
@media (max-width: 900px) {
  .面包屑 {
    padding-left: 12px;

    :deep(.el-breadcrumb__item:not(:last-child)) {
      display: none;
    }

    :deep(.el-breadcrumb__separator) {
      display: none;
    }
  }
}
</style>
