<template>
  <div
    class="custom-task-node"
    :style="{ '--node-bg': props.data.bgColor }"
  >
    <div class="node-header">
      <div class="status-indicator"></div>
      <div class="node-actions">
        <button class="action-btn restart-btn" @click.stop="onReset" title="Reset Task" v-if="props.data.bgColor !== '#e0e0e0'">↺</button>
        <button class="action-btn complete-btn" @click.stop="onComplete" title="Force Complete" v-if="props.data.bgColor !== '#81c784'">✔️</button>
        <button class="action-btn fail-btn" @click.stop="onFail" title="Force Fail" v-if="props.data.bgColor !== '#e57373'">⚠️</button>
        <button class="action-btn edit-btn" @click.stop="onEdit" title="Edit Name">✎</button>
        <button class="action-btn delete-btn" @click.stop="onDelete" title="Delete Task">×</button>
      </div>
    </div>
    <div class="node-content">
      <span class="node-label">{{ props.label.split(' (')[0] }}</span>
      <span class="node-status-text" :class="getStatusClass()">{{ props.label.split('(')[1].replace(')', '') }}</span>
    </div>

    <!-- Handles for drawing incoming and outgoing edges -->
    <Handle type="target" :position="Position.Top" class="custom-handle" />
    <Handle type="source" :position="Position.Bottom" class="custom-handle" />
  </div>
</template>

<script setup lang="ts">
import { Handle, Position } from '@vue-flow/core'
import { defineProps } from 'vue'

const props = defineProps(['id', 'label', 'data'])

const emit = defineEmits(['delete-task', 'edit-task', 'fail-task', 'complete-task', 'reset-task'])

const onReset = () => {
  emit('reset-task', props.id)
}

const onComplete = () => {
  emit('complete-task', props.id)
}

const onFail = () => {
  emit('fail-task', props.id)
}

const onDelete = () => {
  emit('delete-task', props.id)
}

const onEdit = () => {
  const currentName = props.label.substring(0, props.label.lastIndexOf(' (')) || props.label
  emit('edit-task', props.id, currentName)
}

const getStatusClass = () => {
  const status = props.label.split('(')[1]?.replace(')', '');
  if (!status) return 'status-pending';
  return `status-${status}`;
}
</script>

<style scoped>
.custom-task-node {
  padding: 16px;
  border-radius: 12px;
  background: white;
  min-width: 180px;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
  border-top: 4px solid var(--node-bg, #e0e0e0);
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.custom-task-node:hover {
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
  transform: translateY(-2px);
}

.node-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.status-indicator {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background-color: var(--node-bg, #e0e0e0);
  box-shadow: 0 0 8px var(--node-bg, #e0e0e0);
}

.node-actions {
  display: flex;
  gap: 6px;
}

.action-btn {
  background: #f3f4f6;
  border: none;
  border-radius: 6px;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s ease;
  color: #4b5563;
}

.action-btn:hover {
  background: #e5e7eb;
  transform: scale(1.1);
}

.delete-btn:hover { color: #ef4444; background: #fee2e2; }
.edit-btn:hover { color: #3b82f6; background: #dbeafe; }
.fail-btn:hover { color: #f59e0b; background: #fef3c7; }
.complete-btn:hover { color: #10b981; background: #d1fae5; }
.restart-btn:hover { color: #6366f1; background: #e0e7ff; }

.node-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
  text-align: left;
}

.node-label {
  font-size: 15px;
  font-weight: 600;
  color: #1f2937;
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.node-status-text {
  font-size: 12px;
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: #6b7280;
}

.status-completed { color: #10b981; }
.status-failed { color: #ef4444; }
.status-running, .status-queued { color: #f59e0b; }

:deep(.custom-handle) {
  width: 10px;
  height: 10px;
  background: #9ca3af;
  border: 2px solid white;
  transition: all 0.2s ease;
}

:deep(.custom-handle:hover) {
  background: #4f46e5;
  transform: scale(1.2);
}
</style>
