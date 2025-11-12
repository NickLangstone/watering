<script>
  export let valve;
  export let onOpen;
  export let onClose;
  export let onOpenTimed;
  export let onSchedule;

  let timedDuration = 300; // 5 minutes default

  $: isOpen = valve.state === 'OPEN';
  $: isClosed = valve.state === 'CLOSED';
  $: isUnknown = valve.state === 'UNKNOWN';
  $: isError = valve.state === 'ERROR';

  $: stateColor = isOpen ? 'bg-green-100 border-green-500' :
                  isClosed ? 'bg-gray-100 border-gray-400' :
                  isError ? 'bg-red-100 border-red-500' :
                  'bg-yellow-100 border-yellow-500';

  $: stateBadge = isOpen ? 'bg-green-500 text-white' :
                  isClosed ? 'bg-gray-500 text-white' :
                  isError ? 'bg-red-500 text-white' :
                  'bg-yellow-500 text-white';

  function handleOpenTimed() {
    onOpenTimed(valve.id, timedDuration);
  }
</script>

<div class="border-2 rounded-lg p-6 {stateColor} transition-colors">
  <div class="flex justify-between items-start mb-4">
    <div>
      <h3 class="text-xl font-bold text-gray-800">{valve.name}</h3>
      <p class="text-sm text-gray-600 mt-1">{valve.description}</p>
    </div>
    <span class="px-3 py-1 rounded-full text-sm font-semibold {stateBadge}">
      {valve.state}
    </span>
  </div>

  <div class="flex flex-wrap gap-2 mt-4">
    <button
      on:click={() => onOpen(valve.id)}
      disabled={isOpen}
      class="px-4 py-2 bg-green-600 text-white rounded hover:bg-green-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
    >
      Open
    </button>

    <button
      on:click={() => onClose(valve.id)}
      disabled={isClosed}
      class="px-4 py-2 bg-gray-600 text-white rounded hover:bg-gray-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
    >
      Close
    </button>

    <div class="flex gap-2 items-center">
      <input
        type="number"
        bind:value={timedDuration}
        min="60"
        max="3600"
        step="60"
        class="w-20 px-2 py-2 border rounded"
        placeholder="Seconds"
      />
      <button
        on:click={handleOpenTimed}
        class="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 transition-colors"
      >
        Open for {Math.floor(timedDuration / 60)}m
      </button>
    </div>

    <button
      on:click={() => onSchedule(valve)}
      class="px-4 py-2 bg-purple-600 text-white rounded hover:bg-purple-700 transition-colors"
    >
      Schedule
    </button>
  </div>

  <div class="mt-3 text-xs text-gray-500">
    Type: {valve.type}
  </div>
</div>

