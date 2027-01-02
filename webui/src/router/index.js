import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '../views/LoginView.vue'
import ConversationsView from '../views/ConversationsView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: LoginView
    },
    {
      path: '/conversations',
      name: 'conversations',
      component: ConversationsView
    },
    {
      path: '/conversations/:id',
      name: 'chat',
      component: () => import('../views/ChatView.vue')
    },
    {
      path: '/profile',
      name: 'profile',
      component: () => import('../views/ProfileView.vue')
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/'
    }
  ]
})

router.beforeEach(to => {
  const loggedIn = localStorage.getItem('user') !== null
  if (to.name === 'home' && loggedIn) return '/conversations'
  if (to.name !== 'home' && !loggedIn) return '/'
})

export default router