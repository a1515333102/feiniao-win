<template>
  <div class="logo">
    <div class="logo-mark">
      <img src="@/assets/logo4_64_64.png"/>
    </div>
    <div class="logo-text" v-show="!is折叠">
      <span class="logo-kicker">KUAIYAN</span>
      <el-link href="https://www.fnkuaiyan.cn/" target="_blank" :underline="false">
        <h2 class="title">应用管理系统</h2>
      </el-link>
    </div>
  </div>
</template>

<script  setup >

defineProps({
  is折叠:{
    type:Boolean,
  }
})
</script>

<style scoped>
.logo{
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 15px;
  height: 56px;
  overflow: hidden;
  white-space: nowrap;
  border-bottom: 1px solid rgba(255, 255, 255, 0.07);
  background: rgba(0, 0, 0, 0.18);
}

.logo-mark{
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(196, 130, 14, 0.35);
  border-radius: 2px;
  background: rgba(196, 130, 14, 0.08);
}

.logo-mark img{
  height: 20px;
  width: 20px;
  object-fit: contain;
}

.logo-text{
  display: flex;
  flex-direction: column;
  justify-content: center;
  min-width: 0;
}

.logo-kicker{
  font-family: var(--ky-font-mono, monospace);
  font-size: 9px;
  line-height: 1;
  letter-spacing: 0.22em;
  color: rgba(196, 130, 14, 0.85);
  margin-bottom: 3px;
}

.title{
  font-size: 15px;
  line-height: 1;
  font-weight: 700;
  letter-spacing: 0.02em;
  color: #f2efe8;
  margin: 0;
}

/* el-link 覆盖默认蓝色 */
.logo-text :deep(.el-link) {
  justify-content: flex-start;
  font-size: inherit;
}
.logo-text :deep(.el-link:hover .title) {
  color: #f6d9a4;
}
</style>
