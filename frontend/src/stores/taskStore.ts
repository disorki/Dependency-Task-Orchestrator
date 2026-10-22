import { defineStore } from 'pinia'
import axios from 'axios'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8100'

export interface Task {
  id: number;
  name: string;
  status: string;
  retry_count: number;
}

export interface Dependency {
  parent_task_id: number;
  child_task_id: number;
}

export const useTaskStore = defineStore('tasks', {
  state: () => ({
    tasks: [] as Task[],
    dependencies: [] as Dependency[],
    elements: [] as any[],
  }),
  actions: {
    async fetchGraphData() {
      try {
        const [tasksResp, depsResp] = await Promise.all([
          axios.get(`${API_URL}/api/tasks`),
          axios.get(`${API_URL}/api/dependencies`)
        ])
        if (tasksResp.data) {
          this.tasks = tasksResp.data;
        }
        if (depsResp.data) {
          this.dependencies = depsResp.data;
        }
        this.updateElements();
      } catch (error) {
        console.error("Failed to fetch graph data", error);
      }
    },
    updateElements() {

      const currentTaskIds = new Set(this.tasks.map(t => t.id.toString()));
      const currentEdgeIds = new Set(this.dependencies.map(d => `e-${d.parent_task_id}-${d.child_task_id}`));

      this.elements = this.elements.filter(e => {
        if (e.source && e.target) {
          return currentEdgeIds.has(e.id);
        } else {
          return currentTaskIds.has(e.id);
        }
      });


      this.tasks.forEach((task, index) => {
        let bgColor = '#e0e0e0'
        if (task.status === 'queued' || task.status === 'running') {
          bgColor = '#ffe082'
        } else if (task.status === 'completed') {
          bgColor = '#81c784'
        } else if (task.status === 'failed') {
          bgColor = '#e57373'
        }

        const existingNodeIndex = this.elements.findIndex((e: any) => e.id === task.id.toString());

        if (existingNodeIndex !== -1) {
          this.elements[existingNodeIndex] = {
            ...this.elements[existingNodeIndex],
            label: `${task.name} (${task.status})`,
            data: { bgColor }
          };
        } else {
          this.elements.push({
            id: task.id.toString(),
            type: 'customTask',
            label: `${task.name} (${task.status})`,
            position: { x: (index % 3) * 200 + 50, y: Math.floor(index / 3) * 100 + 50 },
            data: { bgColor }
          });
        }
      });


      this.dependencies.forEach(dep => {
        const edgeId = `e-${dep.parent_task_id}-${dep.child_task_id}`;
        const existingEdge = this.elements.find(e => e.id === edgeId);

        if (!existingEdge) {
          this.elements.push({
            id: edgeId,
            source: dep.parent_task_id.toString(),
            target: dep.child_task_id.toString(),
            animated: true,
          });
        }
      });
    },
    async resetTasks() {
      try {
        await axios.post(`${API_URL}/api/workflows/reset`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to reset tasks", error)
      }
    },
    async seedNewWorkflow() {
      try {
        await axios.post(`${API_URL}/api/workflows/seed`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to seed new workflow", error)
      }
    },
    async failTask(id: string) {
      try {
        await axios.post(`${API_URL}/api/tasks/${id}/fail`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to mark task as failed", error)
      }
    },
    async completeTask(id: string) {
      try {
        await axios.post(`${API_URL}/api/tasks/${id}/complete`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to mark task as completed", error)
      }
    },
    async resetSingleTask(id: string) {
      try {
        await axios.post(`${API_URL}/api/tasks/${id}/reset`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to reset task", error)
      }
    },
    async deleteTask(id: string) {
      try {
        await axios.delete(`${API_URL}/api/tasks/${id}`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to delete task", error)
      }
    },
    async createTask(name: string) {
      try {
        await axios.post(`${API_URL}/api/tasks`, { name })
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to create task", error)
      }
    },
    async updateTaskName(id: string, name: string) {
      try {
        await axios.put(`${API_URL}/api/tasks/${id}`, { name })
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to update task", error)
      }
    },
    async createDependency(parentId: string, childId: string) {
      try {
        await axios.post(`${API_URL}/api/dependencies`, {
          parent_task_id: parseInt(parentId),
          child_task_id: parseInt(childId)
        })
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to create dependency", error)
        if (axios.isAxiosError(error) && error.response?.status === 409) {
          alert(`Dependency rejected: ${error.response.data?.error}`)
        }
        await this.fetchGraphData()
      }
    },
    async deleteDependency(parentId: string, childId: string) {
      try {
        await axios.delete(`${API_URL}/api/dependencies/${parentId}/${childId}`)
        await this.fetchGraphData()
      } catch (error) {
        console.error("Failed to delete dependency", error)
      }
    }
  }
})
