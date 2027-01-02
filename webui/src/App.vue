<script>
import { RouterLink, RouterView } from 'vue-router'
import * as api from './services/api.js'
import UserAvatar from './components/UserAvatar.vue'

export default {
  components: { RouterLink, RouterView, UserAvatar },
  data() {
    return {
      user: null,
      conversations: [],
      timer: null,
      listError: null,
      showModal: false,
      modalMode: 'group',
      modalError: null,
      newGroupName: '',
      search: '',
      users: [],
      selectedMembers: []
    }
  },
  computed: {
    otherUsers() {
      return this.users.filter(u => u.id !== this.user.id)
    },
    foundUsers() {
      const q = this.search.trim().toLowerCase()
      return this.otherUsers.filter(u => u.username.toLowerCase().includes(q))
    },
    inList() {
      return this.$route.name === 'conversations'
    }
  },
  mounted() {
    this.loadUser()
  },
  beforeUnmount() {
    this.stopPolling()
  },
  methods: {
    loadUser() {
      try {
        this.user = JSON.parse(localStorage.getItem('user'))
      } catch (e) {
        this.user = null
      }
      if (this.user) {
        this.startPolling()
      } else {
        this.stopPolling()
      }
    },
    startPolling() {
      if (this.timer) return
      this.loadConversations()
      this.timer = setInterval(this.loadConversations, 2000)
    },
    stopPolling() {
      clearInterval(this.timer)
      this.timer = null
    },
    async loadConversations() {
      if (!this.user) return
      try {
        const list = await api.getMyConversations()
        list.sort((a, b) => (b.last_message_time || '').localeCompare(a.last_message_time || '') || b.id - a.id)
        this.conversations = list
        this.listError = null
        if (this.showModal) {
          this.users = await api.getUsers()
        }
      } catch (e) {
        if (e.response && e.response.status === 401) {
          this.doLogout()
        } else {
          this.listError = 'Server non raggiungibile, riprovo...'
        }
      }
    },
    displayName(conv) {
      return conv.name || (conv.is_group ? 'Gruppo' : 'Chat')
    },
    lastTime(conv) {
      if (!conv.last_message_time) return ''
      return new Date(conv.last_message_time).toLocaleString('it-IT', {
        day: '2-digit', month: '2-digit', year: '2-digit', hour: '2-digit', minute: '2-digit'
      })
    },
    doLogout() {
      this.stopPolling()
      localStorage.removeItem('user')
      localStorage.removeItem('token')
      this.user = null
      this.conversations = []
      this.$router.push({ path: '/' })
    },
    async openModal(mode) {
      this.modalMode = mode
      this.modalError = null
      this.newGroupName = ''
      this.search = ''
      this.selectedMembers = []
      this.showModal = true
      try {
        this.users = await api.getUsers()
      } catch (e) {
        this.modalError = 'Impossibile caricare la lista utenti.'
      }
    },
    async createGroup() {
      const name = this.newGroupName.trim()
      if (!name) {
        this.modalError = 'Inserisci un nome per il gruppo.'
        return
      }
      if (!this.selectedMembers.length) {
        this.modalError = 'Seleziona almeno un membro.'
        return
      }
      try {
        const conv = await api.createConversation(name, true, [this.user.id, ...this.selectedMembers])
        this.showModal = false
        await this.loadConversations()
        this.$router.push(`/conversations/${conv.id}`)
      } catch (e) {
        this.modalError = 'Creazione del gruppo non riuscita.'
      }
    },
    async startDirect(u) {
      try {
        const conv = await api.createConversation('', false, [this.user.id, u.id])
        this.showModal = false
        await this.loadConversations()
        this.$router.push(`/conversations/${conv.id}`)
      } catch (e) {
        this.modalError = 'Impossibile creare la chat.'
      }
    }
  },
  watch: {
    $route() {
      this.loadUser()
    }
  }
}
</script>

<template>
  <div id="app">
    <div v-if="user" class="app-container">
      <aside class="sidebar" :class="{ 'hide-narrow': !inList }">
        <header class="top-bar">
          <RouterLink to="/profile" class="user-info">
            <UserAvatar :src="user.photo_url" :name="user.username" />
            <span class="username">{{ user.username }}</span>
          </RouterLink>
          <button @click="doLogout" class="wt-link">Logout</button>
        </header>

        <div class="chat-list-container">
          <p v-if="listError" class="error empty-list">{{ listError }}</p>
          <p v-if="!conversations.length" class="empty-list">Nessuna chat per ora.</p>
          <ul class="chat-list">
            <li v-for="conv in conversations" :key="conv.id">
              <RouterLink :to="`/conversations/${conv.id}`" class="chat-item" active-class="active">
                <UserAvatar :src="conv.photo_url" :name="displayName(conv)" />
                <div class="chat-text">
                  <span class="chat-name">{{ displayName(conv) }}</span>
                  <span class="chat-preview">
                    <span v-if="conv.last_message_is_photo" title="Immagine">🖼</span>
                    {{ conv.last_message || (conv.last_message_is_photo ? '' : 'Nessun messaggio') }}
                  </span>
                </div>
                <div class="chat-side">
                  <span class="chat-time">{{ lastTime(conv) }}</span>
                  <span v-if="conv.unread_count" class="unread-badge">{{ conv.unread_count }}</span>
                </div>
              </RouterLink>
            </li>
          </ul>
        </div>

        <div class="sidebar-actions">
          <button class="btn-action" @click="openModal('direct')">Nuova chat</button>
          <button class="btn-action" @click="openModal('group')">Nuovo gruppo</button>
        </div>
      </aside>

      <main class="chat-view" :class="{ 'hide-narrow': inList }">
        <RouterView :conversations="conversations" @refresh="loadConversations" @user-updated="loadUser" />
      </main>

      <div v-if="showModal" class="wt-backdrop" @click.self="showModal = false">
        <div class="wt-modal">
          <h3>{{ modalMode === 'group' ? 'Nuovo gruppo' : 'Nuova chat' }}</h3>
          <input v-if="modalMode === 'group'" v-model="newGroupName" type="text" placeholder="Nome gruppo" />
          <input v-model="search" type="text" placeholder="Cerca utente" />
          <p v-if="modalError" class="error">{{ modalError }}</p>
          <ul class="pick-list">
            <li v-for="u in foundUsers" :key="u.id">
              <label v-if="modalMode === 'group'" class="pick-row">
                <input type="checkbox" :value="u.id" v-model="selectedMembers" />
                <UserAvatar :src="u.photo_url" :name="u.username" :size="28" />
                <span>{{ u.username }}</span>
              </label>
              <button v-else class="pick-row" @click="startDirect(u)">
                <UserAvatar :src="u.photo_url" :name="u.username" :size="28" />
                <span>{{ u.username }}</span>
              </button>
            </li>
            <li v-if="!foundUsers.length" class="empty-list">Nessun utente trovato.</li>
          </ul>
          <div class="modal-actions">
            <button v-if="modalMode === 'group'" @click="createGroup" class="btn-action">Crea</button>
            <button @click="showModal = false" class="wt-link">Annulla</button>
          </div>
        </div>
      </div>
    </div>

    <main v-else>
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
}

.sidebar {
  width: 320px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid var(--border);
}

.chat-view {
  flex: 1;
  min-width: 0;
  background-color: var(--bg);
}

.top-bar {
  height: 60px;
  padding: 0 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--border);
}

.user-info {
  display: flex;
  align-items: center;
  gap: 12px;
  color: inherit;
  text-decoration: none;
}

.chat-list-container {
  flex: 1;
  overflow-y: auto;
}

.chat-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.chat-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  color: inherit;
  text-decoration: none;
}

.chat-item.active {
  background-color: var(--hover);
}

.chat-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.chat-name,
.chat-preview {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.chat-preview {
  font-size: 13px;
  color: var(--muted);
}

.chat-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.chat-time {
  font-size: 12px;
  color: var(--muted);
}

.unread-badge {
  padding: 1px 6px;
  border-radius: 10px;
  background-color: var(--text);
  color: #000000;
  font-size: 12px;
}

.empty-list {
  padding: 16px;
  margin: 0;
  color: var(--muted);
}

.sidebar-actions {
  display: flex;
  gap: 10px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
}

.sidebar-actions .btn-action {
  flex: 1;
}

@media (max-width: 700px) {
  .sidebar {
    width: 100%;
  }

  .hide-narrow {
    display: none;
  }
}
</style>
