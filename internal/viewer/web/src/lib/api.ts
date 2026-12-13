import type { EventDetailResponse, EventsResponse, SessionResponse, TrafficSnapshot } from "@/types/capture";

async function requestJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(path, {
    headers: { Accept: "application/json" },
    signal,
  });
  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload?.error || `Request failed with status ${response.status}`);
  }
  return payload as T;
}

export function fetchSession(signal?: AbortSignal): Promise<SessionResponse> {
  return requestJSON<SessionResponse>("api/session", signal);
}

export function fetchEvents(query: string, signal?: AbortSignal): Promise<EventsResponse> {
  return requestJSON<EventsResponse>(`api/events?${query}`, signal);
}

export function fetchTraffic(query: string, signal: AbortSignal): Promise<TrafficSnapshot> {
  return requestJSON<TrafficSnapshot>(`api/traffic?${query}`, signal);
}

export function fetchEventDetail(sequence: number, signal?: AbortSignal): Promise<EventDetailResponse> {
  return requestJSON<EventDetailResponse>(`api/events/${sequence}`, signal);
}
