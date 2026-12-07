<script>
import * as api from '../services/api.js'
import UserAvatar from '../components/UserAvatar.vue'

export default {
  components: { UserAvatar },
  emits: ['user-updated'],
  data() {
    const me = JSON.parse(localStorage.getItem('user') || '{}')
    return {
      me,
      username: me.username || '',
      photo: me.photo_url || '',
      errormsg: null,
      saved: false,
      saving: false
    }
  },
  methods: {
    async pickPhoto(e) {
      const file = e.target.files[0]
      e.target.value = ''
      if (!file) return
      try {
        this.photo = await api.readImage(file, 128, 0.7)
      } catch (err) {
        this.errormsg = 'Il file scelto non è un\'immagine valida.'
      }
    },
    async save() {
      this.errormsg = null
      this.saved = false
      const name = this.username.trim()
      if (name.length < 3 || name.length > 16) {
        this.errormsg = 'Il nome utente deve avere tra 3 e 16 caratteri.'
        return
      }
      this.saving = true
      try {
        // nome e foto sono due operazioni separate: mandiamo solo quello che è cambiato
        if (name !== this.me.username) {
          await api.setMyUserName(this.me.id, name)
        }
        if (this.photo !== (this.me.photo_url || '')) {
          await api.setMyPhoto(this.me.id, this.photo)
        }
        this.me = { ...this.me, username: name, photo_url: this.photo }
        localStorage.setItem('user', JSON.stringify(this.me))
        this.username = name
        this.saved = true
        this.$emit('user-updated')
      } catch (e) {
        const status = e.response && e.response.status
        if (status === 409) {
          this.errormsg = 'Questo nome utente è già in uso, scegline un altro.'
        } else if (status === 400) {
          this.errormsg = 'Nome utente non valido: servono tra 3 e 16 caratteri.'
        } else {
          this.errormsg = 'Salvataggio non riuscito: ' + e.toString()
        }
      } finally {
        this.saving = false
      }
    }
  }
}
</script>

<template>
  <div class="profile">
    <RouterLink to="/conversations" class="back">&larr; Torna alle chat</RouterLink>
    <h2>Profilo</h2>

    <div class="photo-row">
      <UserAvatar :src="photo" :name="username" :size="80" />
      <div class="photo-actions">
        <label class="btn-action">
          Cambia immagine
          <input type="file" accept="image/*" @change="pickPhoto" hidden />
        </label>
        <button v-if="photo" class="wt-link" @click="photo = ''">Rimuovi</button>
      </div>
    </div>

    <label class="field">
      Nome utente
      <input v-model="username" type="text" maxlength="16" @keydown.enter="save" />
    </label>

    <p v-if="errormsg" class="error">{{ errormsg }}</p>
    <p v-if="saved" class="ok">Profilo aggiornato.</p>

    <button class="btn-action" :disabled="saving" @click="save">Salva</button>
  </div>
</template>

<style scoped>
.profile {
  max-width: 420px;
  padding: 24px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.profile h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 500;
}

.back {
  color: var(--muted);
  font-size: 13px;
  text-decoration: none;
}

.photo-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.photo-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
}

.profile .btn-action {
  align-self: flex-start;
}
</style>
