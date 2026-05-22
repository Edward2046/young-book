import { createRouter, createWebHistory } from 'vue-router'
import Login from '../views/Login.vue'
import Layout from '../views/Layout.vue'
import Dashboard from '../views/Dashboard.vue'
import BloggerList from '../views/blogger/BloggerList.vue'
import BloggerDetail from '../views/blogger/BloggerDetail.vue'
import OrderList from '../views/order/OrderList.vue'

const routes = [
  {
    path: '/login',
    name: 'login',
    component: Login,
    meta: { title: '登录' },
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    meta: { requiresAuth: true },
    children: [
      { path: 'dashboard', name: 'dashboard', component: Dashboard, meta: { title: '数据概览', requiresAuth: true } },
      { path: 'bloggers', name: 'bloggers', component: BloggerList, meta: { title: '博主管理', requiresAuth: true } },
      { path: 'bloggers/:userId', name: 'blogger-detail', component: BloggerDetail, meta: { title: '博主详情', requiresAuth: true } },
      { path: 'orders', name: 'orders', component: OrderList, meta: { title: '商单管理', requiresAuth: true } },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const token = localStorage.getItem('token')

  if (to.path === '/login' && token) {
    return '/dashboard'
  }

  if (to.matched.some((record) => record.meta.requiresAuth) && !token) {
    return '/login'
  }

  return true
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} - Young Book 管理后台` : 'Young Book 管理后台'
})

export default router
