<script setup>
import { RouterView } from 'vue-router'
</script>

<template>
  <el-container class="app-container">
    <el-header class="app-header">
      <div class="logo">
        <el-icon :size="24"><Money /></el-icon>
        <span class="title">汇率与关税查询</span>
        <span class="title-en">Exchange &amp; Tariff Lookup</span>
      </div>
      <el-menu
        :default-active="$route.path"
        mode="horizontal"
        router
        :ellipsis="false"
        class="nav-menu"
      >
        <el-menu-item index="/rate">
          <el-icon><Refresh /></el-icon>汇率换算
        </el-menu-item>
        <el-menu-item index="/tariff">
          <el-icon><Calculator /></el-icon>关税计算
        </el-menu-item>
        <el-menu-item index="/hscode">
          <el-icon><Search /></el-icon>HS 编码查询
        </el-menu-item>
      </el-menu>
    </el-header>
    <el-main class="app-main">
      <RouterView />
    </el-main>
    <el-footer class="app-footer">
      <span>数据源：Frankfurter API (ECB) · 关税数据基于中国海关公开税率，仅供参考</span>
    </el-footer>
  </el-container>
</template>

<style>
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  background: #f5f7fa;
}
.app-container {
  min-height: 100vh;
}
.app-header {
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  padding: 0 24px;
  height: 60px;
  flex-wrap: wrap;
}
.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #409eff;
  margin-right: 32px;
}
.logo .title {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}
.logo .title-en {
  font-size: 13px;
  color: #909399;
}
.nav-menu {
  border-bottom: none;
  flex: 1;
}
.app-main {
  max-width: 1100px;
  width: 100%;
  margin: 0 auto;
  padding: 24px 16px;
}
.app-footer {
  text-align: center;
  color: #909399;
  font-size: 12px;
  line-height: 60px;
  background: #fff;
  border-top: 1px solid #e4e7ed;
}
.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0 0 4px;
}
.page-desc {
  color: #909399;
  margin: 0 0 20px;
  font-size: 13px;
}
</style>
