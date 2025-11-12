<script>
  import { onMount, onDestroy } from 'svelte';
  import ValveCard from './lib/ValveCard.svelte';
  import HistoryTable from './lib/HistoryTable.svelte';
  import ScheduleEditor from './lib/ScheduleEditor.svelte';
  import * as api from './lib/api.js';

  let valves = [];
  let history = [];
  let loading = true;
  let error = null;
  let lastUpdate = null;
  let refreshInterval;
  let selectedValve = null;

  async function loadData() {
    try {
      const valvesData = await api.getValves();
      valves = valvesData.valves || [];
      lastUpdate = valvesData.time;

      const historyData = await api.getAllHistory(50);
      history = historyData.history || [];

      error = null;
    } catch (err) {
      error = err.message;
      console.error('Failed to load data:', err);
    } finally {
      loading = false;
    }
  }

  async function handleOpen(id) {
    try {
      await api.openValve(id);
      await loadData();
    } catch (err) {
      error = err.message;
    }
  }

  async function handleClose(id) {
    try {
      await api.closeValve(id);
      await loadData();
    } catch (err) {
      error = err.message;
    }
  }

  async function handleOpenTimed(id, duration) {
    try {
      await api.openValveTimed(id, duration);
      await loadData();
    } catch (err) {
      error = err.message;
    }
  }

  function handleSchedule(valve) {
    selectedValve = valve;
  }

  function handleScheduleClose() {
    selectedValve = null;
  }

  onMount(() => {
    loadData();
    // Refresh every 10 seconds
    refreshInterval = setInterval(loadData, 10000);
  });

  onDestroy(() => {
    if (refreshInterval) {
      clearInterval(refreshInterval);
    }
  });

  function formatTime(timestamp) {
    if (!timestamp) return '';
    const date = new Date(timestamp);
    return date.toLocaleTimeString();
  }
</script>

<main class="min-h-screen bg-gradient-to-br from-blue-50 to-green-50">
  <div class="container mx-auto px-4 py-8">
    <!-- Header -->
    <header class="mb-8">
      <h1 class="text-4xl font-bold text-gray-800 mb-2">
        🌱 Garden Watering System
      </h1>
      <p class="text-gray-600">
        Automated watering control for your garden
      </p>
      {#if lastUpdate}
        <p class="text-sm text-gray-500 mt-2">
          Last updated: {formatTime(lastUpdate)}
        </p>
      {/if}
    </header>

    <!-- Error Message -->
    {#if error}
      <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-6" role="alert">
        <strong class="font-bold">Error:</strong>
        <span class="block sm:inline">{error}</span>
        <button
          on:click={() => error = null}
          class="float-right text-red-700 hover:text-red-900"
        >
          ×
        </button>
      </div>
    {/if}

    <!-- Loading State -->
    {#if loading}
      <div class="text-center py-12">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-green-600"></div>
        <p class="mt-4 text-gray-600">Loading...</p>
      </div>
    {:else}
      <!-- Valves Section -->
      <section class="mb-8">
        <h2 class="text-2xl font-semibold text-gray-800 mb-4">Valves</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {#each valves as valve (valve.id)}
            <ValveCard
              {valve}
              onOpen={handleOpen}
              onClose={handleClose}
              onOpenTimed={handleOpenTimed}
              onSchedule={handleSchedule}
            />
          {/each}
        </div>
      </section>

      <!-- History Section -->
      <section>
        <HistoryTable {history} />
      </section>
    {/if}

    <!-- Footer -->
    <footer class="mt-12 text-center text-gray-500 text-sm">
      <p>Built with Go, Svelte, and ❤️ for reliable garden watering</p>
    </footer>
  </div>

  <!-- Schedule Editor Modal -->
  <ScheduleEditor valve={selectedValve} onClose={handleScheduleClose} />
</main>

<style>
  :global(body) {
    margin: 0;
    padding: 0;
  }
</style>
