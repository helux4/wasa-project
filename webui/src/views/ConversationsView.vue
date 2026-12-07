<script>
export default {
  props: {
    conversations: { type: Array, default: () => [] }
  }
}
</script>

<template>
  <div class="empty">
    <h2>WASAText</h2>
    <p v-if="conversations.length">Scegli una chat dalla lista per iniziare a scrivere.</p>
    <p v-else>Non hai ancora nessuna chat. Creane una con "Nuova chat" o "Nuovo gruppo".</p>
  </div>
</template>

<style scoped>
.empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px;
  color: var(--muted);
  text-align: center;
}

.empty h2 {
  color: var(--text);
  font-weight: 500;
}
</style>
