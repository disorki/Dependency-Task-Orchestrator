<template>
  <div class="app-layout">
    <header class="app-header">
      <div class="header-content">
        <h2 class="app-title">
          <span class="logo-icon">🖇️</span>
          Dependency Task Orchestrator
        </h2>
        <div class="header-actions">
          <button class="primary-btn" @click="openCreateTaskModal">
            <span class="btn-icon">+</span> Add Task
          </button>
          <button class="warning-btn" @click="resetTasks">
            <span class="btn-icon">↺</span> Reset All
          </button>
          <button class="success-btn" @click="seedWorkflow">
            <span class="btn-icon">⚡</span> Generate Flow
          </button>
        </div>
      </div>
    </header>
    <div style="flex-grow: 1; position: relative;">
      <VueFlow 
        v-model:nodes="nodes" 
        v-model:edges="edges" 
        @nodes-change="onNodesChange"
        @edges-change="onEdgesChange"
        @connect="onConnect"
        :default-zoom="1.5" 
        :min-zoom="0.2" 
        :max-zoom="4" 
        fit-view-on-init>
        <template #node-customTask="nodeProps">
          <TaskNode v-bind="nodeProps" @delete-task="openDeleteConfirmModal" @edit-task="openEditTaskModal" @fail-task="onFailTask" @reset-task="onResetTask" />
        </template>
        
        <Background />
        <Controls />
      </VueFlow>
    </div>

    <!-- Modals -->
    <InputModal 
      :isOpen="isInputModalOpen"
      :title="inputModalTitle"
      :initialValue="inputModalValue"
      @submit="onInputModalSubmit"
      @cancel="closeModals"
    />

    <InputModal 
      :isOpen="isConfirmModalOpen"
      :title="confirmModalTitle"
      initialValue=""
      @submit="onConfirmModalSubmit"
      @cancel="closeModals"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { VueFlow, useVueFlow } from '@vue-flow/core'
import type { Node, Edge, NodeChange, EdgeChange } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'

import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'

import { useTaskStore } from './stores/taskStore'
import TaskNode from './components/TaskNode.vue'
import InputModal from './components/InputModal.vue'

const taskStore = useTaskStore()
const { applyNodeChanges, applyEdgeChanges } = useVueFlow()

let interval: number | undefined
const nodes = ref<Node[]>([])
const edges = ref<Edge[]>([])


const isInputModalOpen = ref(false)
const inputModalTitle = ref('')
const inputModalValue = ref('')
const inputModalAction = ref<'create' | 'edit'>('create')
const activeTaskId = ref<string | null>(null)

const isConfirmModalOpen = ref(false)
const confirmModalTitle = ref('')


const openCreateTaskModal = () => {
  inputModalTitle.value = 'Create New Task'
  inputModalValue.value = 'New Task'
  inputModalAction.value = 'create'
  activeTaskId.value = null
  isInputModalOpen.value = true
}

const openEditTaskModal = (id: string, currentName: string) => {
  inputModalTitle.value = 'Edit Task Name'
  inputModalValue.value = currentName
  inputModalAction.value = 'edit'
  activeTaskId.value = id
  isInputModalOpen.value = true
}

const openDeleteConfirmModal = (id: string) => {
  confirmModalTitle.value = 'Type "delete" to confirm task removal'
  activeTaskId.value = id
  isConfirmModalOpen.value = true
}

const closeModals = () => {
  isInputModalOpen.value = false
  isConfirmModalOpen.value = false
  activeTaskId.value = null
}


const onInputModalSubmit = async (val: string) => {
  if (inputModalAction.value === 'create') {
    await taskStore.createTask(val)
  } else if (inputModalAction.value === 'edit' && activeTaskId.value) {
    await taskStore.updateTaskName(activeTaskId.value, val)
  }
  closeModals()
}

const onConfirmModalSubmit = async (val: string) => {
  if (val.toLowerCase() === 'delete' && activeTaskId.value) {
    await taskStore.deleteTask(activeTaskId.value)
    closeModals()
  } else {
    alert('You must type "delete" to confirm.')
  }
}


const resetTasks = async () => {
  await taskStore.resetTasks()
}

const seedWorkflow = async () => {
  await taskStore.seedNewWorkflow()
}

const onFailTask = async (id: string) => {
  await taskStore.failTask(id)
}

const onResetTask = async (id: string) => {
  await taskStore.resetSingleTask(id)
}

const onConnect = async (params: any) => {
  if (params.source && params.target) {
    await taskStore.createDependency(params.source, params.target)
  }
}

watch(() => taskStore.elements, (newElements) => {
  const newNodes = newElements.filter(e => !('source' in e)) as Node[]
  const newEdges = newElements.filter(e => 'source' in e) as Edge[]


  newNodes.forEach(n => {
    const existing = nodes.value.find(node => node.id === n.id)
    if (!existing) {
      nodes.value.push(n)
    } else {
      existing.label = n.label
      existing.style = n.style

      existing.data = { ...n.data }
    }
  })


  newEdges.forEach(e => {
    const existing = edges.value.find(edge => edge.id === e.id)
    if (!existing) {
      edges.value.push(e)
    }
  })


  nodes.value = nodes.value.filter(n => newNodes.some(newN => newN.id === n.id))
  edges.value = edges.value.filter(e => newEdges.some(newE => newE.id === e.id))
}, { deep: true, immediate: true })

const onNodesChange = (changes: NodeChange[]) => {
  applyNodeChanges(changes as any, nodes.value)
}

const onEdgesChange = (changes: EdgeChange[]) => {
  changes.forEach((change: any) => {
    if (change.type === 'remove') {
      const edge = edges.value.find(e => e.id === change.id);
      if (edge) {
        taskStore.deleteDependency(edge.source, edge.target);
      }
    }
  });
  
  applyEdgeChanges(changes as any, edges.value)
}

onMounted(async () => {
  await taskStore.fetchGraphData()


  interval = setInterval(async () => {
    await taskStore.fetchGraphData()
  }, 1000)
})

onUnmounted(() => {
  if (interval) clearInterval(interval)
})
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap');

html, body {
  margin: 0;
  padding: 0;
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
  background-color: #f3f4f6;
  color: #1f2937;
}

.app-layout {
  height: 100vh;
  width: 100vw;
  display: flex;
  flex-direction: column;
}

.app-header {
  background: #111827;
  color: white;
  padding: 16px 24px;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
  z-index: 10;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  max-width: 1600px;
  margin: 0 auto;
  width: 100%;
}

.app-title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 12px;
  letter-spacing: -0.025em;
}

.logo-icon {
  font-size: 24px;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.primary-btn, .warning-btn, .success-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  font-family: 'Inter', sans-serif;
  cursor: pointer;
  transition: all 0.2s ease;
  color: white;
}

.primary-btn {
  background: #3b82f6;
  box-shadow: 0 2px 4px rgba(59, 130, 246, 0.3);
}
.primary-btn:hover { background: #2563eb; transform: translateY(-1px); }

.warning-btn {
  background: #ef4444;
  box-shadow: 0 2px 4px rgba(239, 68, 68, 0.3);
}
.warning-btn:hover { background: #dc2626; transform: translateY(-1px); }

.success-btn {
  background: #10b981;
  box-shadow: 0 2px 4px rgba(16, 185, 129, 0.3);
}
.success-btn:hover { background: #059669; transform: translateY(-1px); }

.btn-icon {
  font-size: 16px;
  font-weight: bold;
}
</style>
