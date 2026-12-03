<template>
  <!-- 主内容滚动容器：TabBar 固定不滚，页面内容自己滚，更像仪表盘 -->
  <div class="app-main">
    <router-view></router-view>
  </div>
</template>

<script setup lang='ts'>

</script>

<style scoped lang="scss">
.app-main {
  flex: 1;
  min-height: 0;
  overflow: auto;
  overflow-x: hidden;
}
</style>
