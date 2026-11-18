<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRidesStore } from '@/stores/rides'
import { useBikesStore } from '@/stores/bikes'

const emit = defineEmits<{
  close: []
  uploaded: [id: string]
}>()

const store = useRidesStore()
const bikesStore = useBikesStore()
const file = ref<File | null>(null)
const title = ref('')
const description = ref('')
const activityType = ref('')
const bikeId = ref('')
const dragging = ref(false)
const submitting = ref(false)
const errorMsg = ref<string | null>(null)

onMounted(() => {
  if (bikesStore.bikes.length === 0) {
    bikesStore.fetchBikes()
  }
})

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  if (input.files && input.files[0]) {
    pickFile(input.files[0])
  }
}

function onDrop(e: DragEvent) {
  dragging.value = false
  const dropped = e.dataTransfer?.files?.[0]
  if (dropped) {
    pickFile(dropped)
  }
}

function pickFile(f: File) {
  file.value = f
  errorMsg.value = null
  if (!title.value) {
    title.value = f.name.replace(/\.gpx$/i, '').replace(/[_-]+/g, ' ')
  }
}

async function submit() {
  if (!file.value) {
    errorMsg.value = 'Select a .gpx file first.'
    return
  }

  submitting.value = true
  errorMsg.value = null
  try {
    const fd = new FormData()
    fd.append('file', file.value)
    if (title.value.trim()) fd.append('title', title.value.trim())
    if (description.value.trim()) fd.append('description', description.value.trim())
    if (activityType.value) fd.append('activity_type', activityType.value)
    if (bikeId.value) fd.append('bike_id', bikeId.value)

    const ride = await store.uploadRide(fd)
    emit('uploaded', ride.id)
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : 'Upload failed'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="overlay" @click.self="emit('close')">
    <div class="modal card">
      <div class="modal-header">
        <h2>Upload GPX Activity</h2>
        <button class="btn" type="button" @click="emit('close')">Close</button>
      </div>

      <form class="form" @submit.prevent="submit">
        <label
          class="dropzone"
          :class="{ active: dragging, hasFile: !!file }"
          @dragover.prevent="dragging = true"
          @dragleave.prevent="dragging = false"
          @drop.prevent="onDrop"
        >
          <input type="file" accept=".gpx,application/gpx+xml,text/xml" hidden @change="onFileChange" />
          <span v-if="file" class="file-name">{{ file.name }} ({{ (file.size / 1024).toFixed(1) }} KB)</span>
          <span v-else class="muted">Drop a .gpx file here (Garmin, Wahoo, Komoot, Strava, Wear OS) or click to browse</span>
        </label>

        <div class="field">
          <label for="ride-title">Title</label>
          <input id="ride-title" v-model="title" type="text" placeholder="Optional — defaults to GPX track name" />
        </div>

        <div class="field">
          <label for="ride-type">Activity Type</label>
          <select id="ride-type" v-model="activityType">
            <option value="">Auto-detect from GPX</option>
            <option value="cycling">Cycling</option>
            <option value="running">Running</option>
            <option value="hiking">Hiking</option>
            <option value="other">Other</option>
          </select>
        </div>

        <div v-if="bikesStore.bikes.length > 0" class="field">
          <label for="ride-bike">Bike (optional)</label>
          <select id="ride-bike" v-model="bikeId">
            <option value="">None</option>
            <option v-for="b in bikesStore.bikes" :key="b.id" :value="b.id">
              {{ b.name }} ({{ b.bike_type }})
            </option>
          </select>
        </div>

        <div class="field">
          <label for="ride-desc">Notes</label>
          <textarea id="ride-desc" v-model="description" rows="2" placeholder="Route conditions, group ride, workout notes..." />
        </div>

        <p v-if="errorMsg" class="error-text">{{ errorMsg }}</p>

        <div class="actions">
          <button class="btn" type="button" @click="emit('close')">Cancel</button>
          <button class="btn btn-primary" type="submit" :disabled="submitting || !file">
            {{ submitting ? 'Analyzing...' : 'Upload & Analyze' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.45);
  display: grid;
  place-items: center;
  padding: 1rem;
  z-index: 1000;
}

.modal {
  width: 100%;
  max-width: 500px;
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1rem;
}

.modal-header h2 {
  margin: 0;
  font-size: 1.1rem;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
}

.dropzone {
  display: block;
  border: 2px dashed var(--border);
  border-radius: 8px;
  padding: 1.5rem 1rem;
  text-align: center;
  cursor: pointer;
  font-size: 0.875rem;
}

.dropzone.active,
.dropzone.hasFile {
  border-color: var(--accent);
  background: #fff7f4;
}

.file-name {
  font-weight: 500;
  color: var(--text);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}

.field label {
  font-size: 0.8rem;
  font-weight: 500;
  color: var(--text-muted);
}

.error-text {
  margin: 0;
  color: var(--red);
  font-size: 0.85rem;
}

.actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 0.25rem;
}
</style>
