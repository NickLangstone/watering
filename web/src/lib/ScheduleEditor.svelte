<script>
  import { getValveSchedules, updateValveSchedules } from './api.js';

  export let valve = null;
  export let onClose = () => {};

  let schedules = [];
  let loading = true;
  let saving = false;
  let error = null;

  const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  const hours = Array.from({ length: 24 }, (_, i) => i);
  const minutes = [0, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55];
  const durations = Array.from({ length: 30 }, (_, i) => i + 1);

  $: if (valve) {
    loadSchedules();
  }

  async function loadSchedules() {
    loading = true;
    error = null;
    try {
      const result = await getValveSchedules(valve.id);
      schedules = result || [];
    } catch (e) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  function addSchedule() {
    schedules = [
      ...schedules,
      {
        name: `Schedule ${schedules.length + 1}`,
        hour: 6,
        minute: 0,
        days: [1, 2, 3, 4, 5, 6, 0], // All days
        duration: 10,
        enabled: true,
      },
    ];
  }

  function deleteSchedule(index) {
    schedules = schedules.filter((_, i) => i !== index);
  }

  function toggleDay(scheduleIndex, day) {
    const schedule = schedules[scheduleIndex];
    const index = schedule.days.indexOf(day);
    if (index > -1) {
      schedule.days = schedule.days.filter((d) => d !== day);
    } else {
      schedule.days = [...schedule.days, day].sort();
    }
    // Trigger reactivity by reassigning the schedules array
    schedules = [...schedules];
  }

  async function saveSchedules() {
    saving = true;
    error = null;
    try {
      await updateValveSchedules(valve.id, schedules);
      onClose();
    } catch (e) {
      error = e.message;
    } finally {
      saving = false;
    }
  }
</script>

{#if valve}
  <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50" on:click={onClose}>
    <div class="bg-white rounded-lg shadow-xl max-w-2xl w-full max-h-[90vh] overflow-y-auto m-4" on:click|stopPropagation>
      <!-- Header -->
      <div class="sticky top-0 bg-white border-b px-6 py-4 flex justify-between items-center">
        <h2 class="text-xl font-semibold">Schedule Editor: {valve.name}</h2>
        <button on:click={onClose} class="text-gray-400 hover:text-gray-600">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <!-- Content -->
      <div class="p-6 space-y-4">
        {#if loading}
          <div class="text-center py-8">Loading schedules...</div>
        {:else if error}
          <div class="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
            {error}
          </div>
        {:else}
          {#each schedules as schedule, index}
            <div class="border rounded-lg p-4 space-y-3">
              <div class="flex justify-between items-start">
                <input
                  type="text"
                  bind:value={schedule.name}
                  class="text-lg font-medium border-0 border-b border-transparent hover:border-gray-300 focus:border-blue-500 focus:outline-none px-1"
                  placeholder="Schedule name"
                />
                <button
                  on:click={() => deleteSchedule(index)}
                  class="text-red-500 hover:text-red-700 text-sm"
                >
                  Delete
                </button>
              </div>

              <div class="grid grid-cols-2 gap-4">
                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">Time</label>
                  <div class="flex gap-2">
                    <select bind:value={schedule.hour} class="border rounded px-2 py-1 flex-1">
                      {#each hours as h}
                        <option value={h}>{String(h).padStart(2, '0')}</option>
                      {/each}
                    </select>
                    <span class="py-1">:</span>
                    <select bind:value={schedule.minute} class="border rounded px-2 py-1 flex-1">
                      {#each minutes as m}
                        <option value={m}>{String(m).padStart(2, '0')}</option>
                      {/each}
                    </select>
                  </div>
                </div>

                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">Duration</label>
                  <select bind:value={schedule.duration} class="border rounded px-2 py-1 w-full">
                    {#each durations as d}
                      <option value={d}>{d} minute{d > 1 ? 's' : ''}</option>
                    {/each}
                  </select>
                </div>
              </div>

              <div>
                <label class="block text-sm font-medium text-gray-700 mb-2">Days</label>
                <div class="flex gap-2">
                  {#each [0, 1, 2, 3, 4, 5, 6] as day}
                    <button
                      on:click={() => toggleDay(index, day)}
                      class="px-3 py-1 rounded border {schedule.days.includes(day)
                        ? 'bg-blue-500 text-white border-blue-500'
                        : 'bg-white text-gray-700 border-gray-300'}"
                    >
                      {dayNames[day]}
                    </button>
                  {/each}
                </div>
              </div>

              <div>
                <label class="flex items-center gap-2">
                  <input type="checkbox" bind:checked={schedule.enabled} class="rounded" />
                  <span class="text-sm font-medium text-gray-700">Enabled</span>
                </label>
              </div>
            </div>
          {/each}

          <button
            on:click={addSchedule}
            class="w-full border-2 border-dashed border-gray-300 rounded-lg py-3 text-gray-600 hover:border-blue-500 hover:text-blue-500 transition-colors"
          >
            + Add Schedule
          </button>
        {/if}
      </div>

      <!-- Footer -->
      <div class="sticky bottom-0 bg-gray-50 border-t px-6 py-4 flex justify-end gap-3">
        <button
          on:click={onClose}
          class="px-4 py-2 border border-gray-300 rounded hover:bg-gray-100"
          disabled={saving}
        >
          Cancel
        </button>
        <button
          on:click={saveSchedules}
          class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 disabled:opacity-50"
          disabled={saving || loading}
        >
          {saving ? 'Saving...' : 'Save'}
        </button>
      </div>
    </div>
  </div>
{/if}

