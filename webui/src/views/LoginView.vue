<script>
import * as api from '../services/api.js'

export default {
  data() {
    return {
      username: '',
      errormsg: null,
      loading: false,
    }
  },
  methods: {
    async doLogin() {
      this.loading = true
      this.errormsg = null
      try {
        const user = await api.login(this.username.trim())
        // l'id fa da token: axios.js lo manda nell'header Authorization
        localStorage.setItem('user', JSON.stringify(user))
        localStorage.setItem('token', user.id)
        this.$router.push('/conversations')
      } catch (e) {
        if (e.response && e.response.status === 400) {
          this.errormsg = 'Il nome utente deve avere tra 3 e 16 caratteri.'
        } else {
          this.errormsg = 'Server non raggiungibile.'
        }
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
<template>
  <div class="login-page">
    <div class="login-card">
      <h2>WASAText</h2>
      <form @submit.prevent="doLogin">
        <label for="username">Username</label>
        <input
          id="username"
          v-model="username"
          type="text"
          placeholder="Inserisci il tuo username"
          required
          :disabled="loading"
        >
        <p v-if="errormsg" class="error">{{ errormsg }}</p>
        <button type="submit" class="btn-action" :disabled="loading">
          {{ loading ? 'Accesso in corso...' : 'Accedi' }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.login-card {
  width: 100%;
  max-width: 360px;
  padding: 28px 24px;
  background-color: var(--card);
  border: 1px solid var(--border);
  border-radius: 8px;
}

.login-card h2 {
  margin: 0 0 16px;
  text-align: center;
}

form {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

label {
  font-size: 13px;
  color: var(--muted);
}

.btn-action {
  margin-top: 6px;
  padding: 10px;
}
</style>
