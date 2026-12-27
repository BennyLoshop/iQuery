import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    {
      path: '/',
      redirect: '/admin',
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { title: '登录' },
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'admin-surveys',
          component: () => import('@/views/AdminSurveysView.vue'),
          meta: { title: '我的问卷', requiresAuth: true },
        },
        {
          path: 'surveys/:id/edit',
          name: 'survey-edit',
          component: () => import('@/views/SurveyEditView.vue'),
          meta: { title: '编辑问卷', requiresAuth: true },
        },
        {
          path: 'surveys/:id/results',
          name: 'survey-results',
          component: () => import('@/views/SurveyResultsView.vue'),
          meta: { title: '问卷结果', requiresAuth: true },
        },
      ],
    },
    {
      path: '/vm/:code',
      name: 'public-survey',
      component: () => import('@/views/PublicSurveyView.vue'),
      meta: { title: '填写问卷' },
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFoundView.vue'),
      meta: { title: '页面不存在' },
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth) {
    if (!auth.user) {
      try {
        await auth.fetchMe()
      } catch {
        // Redirect to login below. The API client also handles auth loss for
        // requests made while already inside the admin area.
      }
    }
    if (!auth.user) {
      return { name: 'login', query: { redirect: to.fullPath } }
    }
  }
  if (to.name === 'login' && auth.user) {
    return { name: 'admin-surveys' }
  }
  return true
})

router.afterEach((to) => {
  if (to.name === 'public-survey') {
    document.title = '填写问卷'
    return
  }
  if (to.meta.title) {
    document.title = `${to.meta.title} - 中育新问卷`
  }
})

export default router
