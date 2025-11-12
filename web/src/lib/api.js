// API client for watering system

const API_BASE = '/api';

export async function getValves() {
  const response = await fetch(`${API_BASE}/valves`);
  if (!response.ok) throw new Error('Failed to fetch valves');
  return response.json();
}

export async function getValve(id) {
  const response = await fetch(`${API_BASE}/valves/${id}`);
  if (!response.ok) throw new Error(`Failed to fetch valve ${id}`);
  return response.json();
}

export async function openValve(id) {
  const response = await fetch(`${API_BASE}/valves/${id}/open`, {
    method: 'POST',
  });
  if (!response.ok) throw new Error(`Failed to open valve ${id}`);
  return response.json();
}

export async function closeValve(id) {
  const response = await fetch(`${API_BASE}/valves/${id}/close`, {
    method: 'POST',
  });
  if (!response.ok) throw new Error(`Failed to close valve ${id}`);
  return response.json();
}

export async function toggleValve(id) {
  const response = await fetch(`${API_BASE}/valves/${id}/toggle`, {
    method: 'POST',
  });
  if (!response.ok) throw new Error(`Failed to toggle valve ${id}`);
  return response.json();
}

export async function openValveTimed(id, duration) {
  const response = await fetch(`${API_BASE}/valves/${id}/open-timed`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ duration }),
  });
  if (!response.ok) throw new Error(`Failed to open valve ${id} with timer`);
  return response.json();
}

export async function getValveHistory(id, limit = 50) {
  const response = await fetch(`${API_BASE}/valves/${id}/history?limit=${limit}`);
  if (!response.ok) throw new Error(`Failed to fetch history for valve ${id}`);
  return response.json();
}

export async function getAllHistory(limit = 100) {
  const response = await fetch(`${API_BASE}/history?limit=${limit}`);
  if (!response.ok) throw new Error('Failed to fetch history');
  return response.json();
}

export async function getValveSchedules(id) {
  const response = await fetch(`${API_BASE}/valves/${id}/schedules`);
  if (!response.ok) throw new Error(`Failed to fetch schedules for valve ${id}`);
  return response.json();
}

export async function updateValveSchedules(id, schedules) {
  const response = await fetch(`${API_BASE}/valves/${id}/schedules`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(schedules),
  });
  if (!response.ok) throw new Error(`Failed to update schedules for valve ${id}`);
  return response.json();
}

