<template>
  <div v-if="isOpen" class="modal-overlay">
    <div class="modal">
      <h3>{{ title }}</h3>
      <input 
        type="text" 
        v-model="inputValue" 
        @keyup.enter="onSubmit" 
        ref="inputRef"
      />
      <div class="modal-actions">
        <button class="cancel-btn" @click="onCancel">Cancel</button>
        <button class="submit-btn" @click="onSubmit">Save</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'

const props = defineProps({
  isOpen: Boolean,
  title: String,
  initialValue: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['submit', 'cancel'])

const inputValue = ref(props.initialValue)
const inputRef = ref<HTMLInputElement | null>(null)

watch(() => props.isOpen, async (newVal) => {
  if (newVal) {
    inputValue.value = props.initialValue
    await nextTick()
    inputRef.value?.focus()
  }
})

const onSubmit = () => {
  if (inputValue.value.trim()) {
    emit('submit', inputValue.value.trim())
  }
}

const onCancel = () => {
  emit('cancel')
}
</script>

<style scoped>
.modal-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(17, 24, 39, 0.6);
  backdrop-filter: blur(4px);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
  animation: fadeIn 0.2s ease;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

.modal {
  background: white;
  padding: 24px;
  border-radius: 12px;
  width: 320px;
  box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
  animation: slideUp 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}

@keyframes slideUp {
  from { transform: translateY(20px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}

.modal h3 {
  margin-top: 0;
  margin-bottom: 16px;
  color: #111827;
  font-size: 18px;
  font-weight: 600;
  font-family: 'Inter', sans-serif;
}

.modal input {
  width: calc(100% - 24px);
  padding: 10px 12px;
  margin-bottom: 24px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  font-size: 14px;
  font-family: 'Inter', sans-serif;
  transition: all 0.2s ease;
  outline: none;
}

.modal input:focus {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.2);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.cancel-btn, .submit-btn {
  padding: 8px 16px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  font-family: 'Inter', sans-serif;
  cursor: pointer;
  transition: all 0.2s ease;
}

.cancel-btn {
  background: #f3f4f6;
  border: 1px solid #e5e7eb;
  color: #4b5563;
}
.cancel-btn:hover { background: #e5e7eb; color: #1f2937; }

.submit-btn {
  background: #3b82f6;
  color: white;
  border: none;
  box-shadow: 0 2px 4px rgba(59, 130, 246, 0.3);
}
.submit-btn:hover { background: #2563eb; transform: translateY(-1px); }
</style>
