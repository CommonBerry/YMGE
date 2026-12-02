<script setup lang="ts">
import { useProjectStore } from '../stores/project'

const project = useProjectStore()
</script>

<template>
  <div class="toasts">
    <button
      v-for="toast in project.toasts"
      :key="toast.id"
      class="toast"
      :class="toast.kind"
      :aria-label="`Dismiss notification: ${toast.message}`"
      @click="project.dismissToast(toast.id)"
    >
      {{ toast.message }}
    </button>
  </div>
</template>

<style scoped>
.toasts {
  position: fixed;
  right: 16px;
  bottom: 32px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  z-index: 50;
  max-width: 420px;
}
.toast {
  padding: 8px 12px;
  border: 1px solid var(--border-modal);
  background: var(--bg-raised);
  box-shadow: none;
  font-size: 12px;
  line-height: 16px;
  text-align: left;
  cursor: pointer;
  animation: toast-in 160ms ease-out;
}
.toast.error { border-color: var(--error); color: var(--error); }
.toast.success { border-color: var(--ok); color: var(--ok); }
@keyframes toast-in {
  from { transform: translateY(8px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}
</style>
