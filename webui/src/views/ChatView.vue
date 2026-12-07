<script>
import * as api from '../services/api.js'
import UserAvatar from '../components/UserAvatar.vue'

const EMOJIS = ['👍', '❤️', '😂', '😮', '😢', '🙏']

export default {
  components: { UserAvatar },
  props: {
    conversations: { type: Array, default: () => [] }
  },
  emits: ['refresh'],
  data() {
    return {
      me: JSON.parse(localStorage.getItem('user')),
      messages: [],
      text: '',
      image: null,
      replyTo: null,
      sending: false,
      errormsg: null,
      notice: null,
      timer: null,
      stick: true,
      emojis: EMOJIS,
      pickerFor: null,
      // inoltro
      showForward: false,
      forwardMsg: null,
      users: [],
      // gruppo
      showGroup: false,
      groupName: '',
      groupPhoto: '',
      groupError: null,
      addIds: []
    }
  },
  computed: {
    chatId() {
      return Number(this.$route.params.id)
    },
    conv() {
      return this.conversations.find(c => c.id === this.chatId) || null
    },
    members() {
      return this.conv ? this.conv.members : []
    },
    // utenti che si possono ancora aggiungere al gruppo
    nonMembers() {
      return this.users.filter(u => !this.members.some(m => m.id === u.id))
    },
    // utenti con cui non c'è ancora una chat diretta
    forwardUsers() {
      return this.users.filter(u =>
        u.id !== this.me.id &&
        !this.conversations.some(c => !c.is_group && c.members.some(m => m.id === u.id))
      )
    }
  },
  watch: {
    chatId() {
      this.reset()
    }
  },
  mounted() {
    this.reset()
  },
  beforeUnmount() {
    clearInterval(this.timer)
  },
  methods: {
    reset() {
      clearInterval(this.timer)
      this.messages = []
      this.text = ''
      this.image = null
      this.replyTo = null
      this.errormsg = null
      this.pickerFor = null
      this.stick = true
      this.load()
      this.timer = setInterval(this.load, 2000)
    },
    async load() {
      const id = this.chatId
      try {
        const msgs = await api.getConversation(id)
        if (id !== this.chatId) return
        this.stick = this.messages.length === 0 || this.nearBottom()
        this.messages = msgs
        this.errormsg = null
        if (this.stick) this.$nextTick(this.scrollToBottom)

        // aprire la chat vale come lettura dei messaggi degli altri
        const unread = msgs.filter(m => m.sender_id !== this.me.id && !m.read_by.includes(this.me.id))
        if (unread.length) {
          await Promise.all(unread.map(m => api.markAsRead(id, m.id, this.me.id)))
          this.$emit('refresh')
        }
      } catch (e) {
        const status = e.response && e.response.status
        if (status === 403 || status === 404) {
          // non siamo più nella conversazione
          this.$emit('refresh')
          this.$router.replace('/conversations')
        } else {
          this.errormsg = 'Connessione al server persa, riprovo...'
        }
      }
    },
    nearBottom() {
      const el = this.$refs.list
      return !el || el.scrollHeight - el.scrollTop - el.clientHeight < 80
    },
    scrollToBottom() {
      const el = this.$refs.list
      if (el) el.scrollTop = el.scrollHeight
    },
    keepBottom() {
      if (this.stick) this.scrollToBottom()
    },

    isMine(m) {
      return m.sender_id === this.me.id
    },
    member(m) {
      return this.members.find(x => x.id === m.sender_id)
    },
    senderName(m) {
      const mem = this.member(m)
      return mem ? mem.username : m.sender_name
    },
    senderPhoto(m) {
      const mem = this.member(m)
      return mem ? mem.photo_url : ''
    },
    original(m) {
      return m.reply_to_id ? this.messages.find(x => x.id === m.reply_to_id) : null
    },
    snippet(m) {
      const t = m.text || 'Immagine'
      return t.length > 60 ? t.slice(0, 60) + '…' : t
    },
    time(ts) {
      return new Date(ts).toLocaleTimeString('it-IT', { hour: '2-digit', minute: '2-digit' })
    },
    reactionGroups(m) {
      const groups = {}
      for (const r of m.reactions) {
        if (!groups[r.emoji]) groups[r.emoji] = { emoji: r.emoji, names: [], mine: false }
        groups[r.emoji].names.push(r.user_id === this.me.id ? 'Tu' : r.username)
        if (r.user_id === this.me.id) groups[r.emoji].mine = true
      }
      return Object.values(groups)
    },

    async pickImage(e) {
      const file = e.target.files[0]
      e.target.value = ''
      if (!file) return
      try {
        this.image = await api.readImage(file)
      } catch (err) {
        this.errormsg = 'Il file scelto non è un\'immagine valida.'
      }
    },
    async send() {
      const text = this.text.trim()
      if (this.sending || (!text && !this.image)) return
      this.sending = true
      try {
        await api.sendMessage(this.chatId, {
          sender_id: this.me.id,
          text,
          image_url: this.image || '',
          reply_to_id: this.replyTo ? this.replyTo.id : 0,
          is_forwarded: false
        })
        this.text = ''
        this.image = null
        this.replyTo = null
        this.stick = true
        await this.load()
        this.$emit('refresh')
      } catch (e) {
        this.errormsg = 'Invio non riuscito.'
      } finally {
        this.sending = false
      }
    },
    async react(m, emoji) {
      this.pickerFor = null
      const mine = m.reactions.find(r => r.user_id === this.me.id)
      try {
        if (mine && mine.emoji === emoji) {
          await api.uncommentMessage(this.chatId, m.id, this.me.id)
        } else {
          await api.commentMessage(this.chatId, m.id, this.me.id, emoji)
        }
        await this.load()
      } catch (e) {
        this.errormsg = 'Reazione non riuscita.'
      }
    },

    async openForward(m) {
      this.forwardMsg = m
      this.showForward = true
      try {
        this.users = await api.getUsers()
      } catch (e) {
        this.users = []
      }
    },
    async forwardTo(convId) {
      const m = this.forwardMsg
      try {
        await api.forwardMessage(this.chatId, m.id, convId)
        this.showForward = false
        this.notice = 'Messaggio inoltrato.'
        setTimeout(() => { this.notice = null }, 3000)
        this.$emit('refresh')
      } catch (e) {
        this.errormsg = 'Inoltro non riuscito.'
        this.showForward = false
      }
    },
    async forwardToUser(u) {
      try {
        const conv = await api.createConversation('', false, [this.me.id, u.id])
        await this.forwardTo(conv.id)
      } catch (e) {
        this.errormsg = 'Inoltro non riuscito.'
        this.showForward = false
      }
    },

    async openGroup() {
      this.groupName = this.conv.name
      this.groupPhoto = this.conv.photo_url
      this.groupError = null
      this.addIds = []
      this.showGroup = true
      try {
        this.users = await api.getUsers()
      } catch (e) {
        this.users = []
      }
    },
    async pickGroupPhoto(e) {
      const file = e.target.files[0]
      e.target.value = ''
      if (!file) return
      try {
        this.groupPhoto = await api.readImage(file, 128, 0.7)
      } catch (err) {
        this.groupError = 'Il file scelto non è un\'immagine valida.'
      }
    },
    async saveGroup() {
      const name = this.groupName.trim()
      if (!name) {
        this.groupError = 'Il nome del gruppo non può essere vuoto.'
        return
      }
      try {
        if (name !== this.conv.name) {
          await api.setGroupName(this.chatId, name)
        }
        if (this.groupPhoto !== this.conv.photo_url) {
          await api.setGroupPhoto(this.chatId, this.groupPhoto)
        }
        if (this.addIds.length) {
          await api.addToGroup(this.chatId, this.addIds)
        }
        this.showGroup = false
        this.$emit('refresh')
      } catch (e) {
        this.groupError = 'Salvataggio non riuscito.'
      }
    },
    async removeMessage(m) {
      if (!confirm('Eliminare il messaggio?')) return
      try {
        await api.deleteMessage(this.chatId, m.id)
        if (this.replyTo && this.replyTo.id === m.id) this.replyTo = null
        await this.load()
        this.$emit('refresh')
      } catch (e) {
        this.errormsg = 'Eliminazione non riuscita.'
      }
    },
    async leaveGroup() {
      if (!confirm('Vuoi abbandonare il gruppo?')) return
      try {
        await api.leaveGroup(this.chatId, this.me.id)
        this.showGroup = false
        this.$emit('refresh')
        this.$router.replace('/conversations')
      } catch (e) {
        this.groupError = 'Non sono riuscito a lasciare il gruppo.'
      }
    }
  }
}
</script>

<template>
  <div class="chat" v-if="conv">
    <header class="chat-header">
      <RouterLink to="/conversations" class="back">&larr;</RouterLink>
      <UserAvatar :src="conv.photo_url" :name="conv.name" />
      <div class="title">
        <span class="name">{{ conv.name || 'Gruppo' }}</span>
        <span v-if="conv.is_group" class="sub">{{ members.map(m => m.username).join(', ') }}</span>
      </div>
      <button v-if="conv.is_group" class="wt-link" @click="openGroup">Info gruppo</button>
    </header>

    <div ref="list" class="messages">
      <p v-if="!messages.length" class="hint">Nessun messaggio. Scrivi per iniziare.</p>

      <div v-for="m in messages" :key="m.id" class="msg-row" :class="{ mine: isMine(m) }">
        <UserAvatar v-if="!isMine(m)" :src="senderPhoto(m)" :name="senderName(m)" :size="28" />
        <div class="bubble">
          <div v-if="!isMine(m) && conv.is_group" class="sender">{{ senderName(m) }}</div>
          <div v-if="m.is_forwarded" class="forwarded">Inoltrato</div>

          <div v-if="original(m)" class="quote">
            <span v-if="original(m).image_url" title="Immagine">🖼</span>
            {{ snippet(original(m)) }}
          </div>

          <img v-if="m.image_url" :src="m.image_url" class="msg-image" @load="keepBottom" />
          <div v-if="m.text" class="text">{{ m.text }}</div>

          <div class="meta">
            <span>{{ time(m.timestamp) }}</span>
            <span v-if="isMine(m)" class="ticks" :class="{ read: m.status === 'read' }">{{ m.status === 'read' ? '✓✓' : '✓' }}</span>
          </div>

          <div v-if="m.reactions.length" class="reactions">
            <button v-for="g in reactionGroups(m)" :key="g.emoji" class="chip" :class="{ mine: g.mine }" @click="react(m, g.emoji)">
              {{ g.emoji }} {{ g.names.join(', ') }}
            </button>
          </div>

          <div class="actions">
            <button class="wt-link" @click="replyTo = m">Rispondi</button>
            <button class="wt-link" @click="pickerFor = pickerFor === m.id ? null : m.id">Reagisci</button>
            <button class="wt-link" @click="openForward(m)">Inoltra</button>
            <button v-if="isMine(m)" class="wt-link" @click="removeMessage(m)">Elimina</button>
          </div>
          <div v-if="pickerFor === m.id" class="picker">
            <button v-for="e in emojis" :key="e" @click="react(m, e)">{{ e }}</button>
          </div>
        </div>
      </div>
    </div>

    <p v-if="errormsg" class="error bar">{{ errormsg }}</p>
    <p v-if="notice" class="ok bar">{{ notice }}</p>

    <div v-if="replyTo" class="reply-banner">
      <span>
        Risposta a {{ senderName(replyTo) }}:
        <span v-if="replyTo.image_url" title="Immagine">🖼</span>
        {{ snippet(replyTo) }}
      </span>
      <button class="wt-link" @click="replyTo = null">Annulla</button>
    </div>
    <div v-if="image" class="image-preview">
      <img :src="image" />
      <button class="wt-link" @click="image = null">Rimuovi</button>
    </div>

    <form class="composer" @submit.prevent="send">
      <label class="wt-link attach" title="Allega immagine">
        Immagine
        <input type="file" accept="image/*" @change="pickImage" hidden />
      </label>
      <textarea v-model="text" rows="1" placeholder="Scrivi un messaggio" @keydown.enter.exact.prevent="send"></textarea>
      <button type="submit" class="btn-action" :disabled="sending">Invia</button>
    </form>

    <div v-if="showForward" class="wt-backdrop" @click.self="showForward = false">
      <div class="wt-modal">
        <h3>Inoltra a</h3>
        <ul class="pick-list">
          <li v-for="c in conversations" :key="'c' + c.id">
            <button class="pick-row" @click="forwardTo(c.id)">
              <UserAvatar :src="c.photo_url" :name="c.name" :size="28" />
              <span>{{ c.name || 'Gruppo' }}</span>
            </button>
          </li>
          <li v-for="u in forwardUsers" :key="'u' + u.id">
            <button class="pick-row" @click="forwardToUser(u)">
              <UserAvatar :src="u.photo_url" :name="u.username" :size="28" />
              <span>{{ u.username }} (nuova chat)</span>
            </button>
          </li>
        </ul>
        <div class="modal-actions">
          <button class="wt-link" @click="showForward = false">Annulla</button>
        </div>
      </div>
    </div>

    <div v-if="showGroup" class="wt-backdrop" @click.self="showGroup = false">
      <div class="wt-modal">
        <h3>Info gruppo</h3>
        <div class="group-photo">
          <UserAvatar :src="groupPhoto" :name="groupName" :size="56" />
          <div class="photo-actions">
            <label class="btn-action">
              Cambia immagine
              <input type="file" accept="image/*" @change="pickGroupPhoto" hidden />
            </label>
            <button v-if="groupPhoto" class="wt-link" @click="groupPhoto = ''">Rimuovi</button>
          </div>
        </div>
        <input v-model="groupName" type="text" placeholder="Nome gruppo" />
        <p class="members-label">Membri: {{ members.map(m => m.username).join(', ') }}</p>
        <template v-if="nonMembers.length">
          <p class="members-label">Aggiungi membri:</p>
          <ul class="pick-list">
            <li v-for="u in nonMembers" :key="u.id">
              <label class="pick-row">
                <input type="checkbox" :value="u.id" v-model="addIds" />
                <UserAvatar :src="u.photo_url" :name="u.username" :size="28" />
                <span>{{ u.username }}</span>
              </label>
            </li>
          </ul>
        </template>
        <p v-if="groupError" class="error">{{ groupError }}</p>
        <div class="modal-actions">
          <button class="wt-link danger" @click="leaveGroup">Abbandona gruppo</button>
          <button class="wt-link" @click="showGroup = false">Chiudi</button>
          <button class="btn-action" @click="saveGroup">Salva</button>
        </div>
      </div>
    </div>
  </div>
  <p v-else class="hint">Caricamento...</p>
</template>

<style scoped>
.chat {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.chat-header {
  height: 60px;
  flex-shrink: 0;
  padding: 0 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-bottom: 1px solid var(--border);
}

.back {
  display: none;
  color: var(--text);
  text-decoration: none;
  font-size: 20px;
}

.title {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  font-weight: 500;
}

.sub {
  font-size: 12px;
  font-weight: normal;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hint {
  color: var(--muted);
  text-align: center;
  padding: 20px;
}

.msg-row {
  display: flex;
  align-items: flex-end;
  gap: 8px;
}

.msg-row.mine {
  justify-content: flex-end;
}

.bubble {
  max-width: 70%;
  padding: 8px 10px;
  border-radius: 10px;
  background-color: var(--hover);
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 14px;
}

.mine .bubble {
  background-color: var(--mine);
}

.sender {
  font-size: 12px;
  font-weight: 600;
  color: #9ec5ff;
}

.forwarded {
  font-size: 12px;
  font-style: italic;
  color: var(--muted);
}

.quote {
  border-left: 3px solid #666666;
  background-color: rgba(255, 255, 255, 0.06);
  padding: 3px 8px;
  font-size: 12px;
  color: #bbbbbb;
}

.msg-image {
  align-self: flex-start;
  max-width: 100%;
  max-height: 280px;
  border-radius: 6px;
}

.text {
  white-space: pre-wrap;
  word-break: break-word;
}

.meta {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
  font-size: 11px;
  color: var(--muted);
}

.ticks.read {
  color: var(--accent);
}

.reactions,
.actions,
.picker {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.chip {
  padding: 1px 8px;
  border: 1px solid transparent;
  border-radius: 12px;
  background-color: #2a2a2a;
  color: var(--text);
  font-size: 12px;
  cursor: pointer;
}

.chip.mine {
  border-color: var(--accent);
}

.actions .wt-link {
  font-size: 11px;
}

.picker button {
  background: none;
  border: none;
  font-size: 20px;
  cursor: pointer;
}

.bar {
  padding: 4px 16px;
}

.reply-banner,
.image-preview {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 16px;
  border-top: 1px solid var(--border);
  font-size: 13px;
  color: #bbbbbb;
}

.image-preview img {
  max-height: 80px;
  border-radius: 4px;
}

.composer {
  flex-shrink: 0;
  display: flex;
  align-items: flex-end;
  gap: 10px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
}

.composer textarea {
  flex: 1;
  resize: none;
  max-height: 120px;
}

.attach {
  padding-bottom: 8px;
}

.group-photo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.photo-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
}

.members-label {
  margin: 0;
  font-size: 13px;
  color: var(--muted);
}

.danger {
  color: var(--error);
  margin-right: auto;
}

@media (max-width: 700px) {
  .back {
    display: inline;
  }

  .bubble {
    max-width: 85%;
  }
}
</style>
