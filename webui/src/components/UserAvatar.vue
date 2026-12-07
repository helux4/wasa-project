<script>
export default {
  props: {
    src: { type: String, default: '' },
    name: { type: String, default: '' },
    size: { type: Number, default: 36 }
  },
  computed: {
    initial() {
      return (this.name || '?').trim().charAt(0).toUpperCase()
    }
  }
}
</script>

<template>
  <img v-if="src" :src="src" class="avatar" :style="{ width: size + 'px', height: size + 'px' }" />
  <span v-else class="avatar letter" :style="{ width: size + 'px', height: size + 'px', fontSize: size * 0.45 + 'px' }">{{ initial }}</span>
</template>

<style scoped>
.avatar {
  flex-shrink: 0;
  border-radius: 50%;
  object-fit: cover;
  background-color: var(--border);
}

.letter {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #cccccc;
  font-weight: 500;
}
</style>
