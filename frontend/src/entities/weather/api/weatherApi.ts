import { isRecord } from '@/shared/api';
import type { WeatherSnapshot } from '../model/types';
import { resolveWmoWeather } from '../model/wmoCode';

const FORECAST_ENDPOINT = 'https://api.open-meteo.com/v1/forecast';
const REQUEST_TIMEOUT_MS = 8000;

export async function fetchCurrentWeather(
  latitude: number,
  longitude: number,
  signal?: AbortSignal,
): Promise<WeatherSnapshot> {
  const params = new URLSearchParams({
    latitude: latitude.toFixed(4),
    longitude: longitude.toFixed(4),
    current: 'temperature_2m,weather_code,is_day',
    timezone: 'auto',
  });

  const controller = new AbortController();
  const timeoutId = window.setTimeout(
    () => controller.abort(),
    REQUEST_TIMEOUT_MS,
  );

  const handleExternalAbort = () => controller.abort();
  if (signal) {
    if (signal.aborted) {
      window.clearTimeout(timeoutId);
      throw new DOMException('Aborted', 'AbortError');
    }
    signal.addEventListener('abort', handleExternalAbort, { once: true });
  }

  try {
    const response = await fetch(`${FORECAST_ENDPOINT}?${params.toString()}`, {
      signal: controller.signal,
    });
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }

    const data: unknown = await response.json();
    const current = isRecord(data) && isRecord(data.current) ? data.current : null;
    if (
      !current ||
      typeof current.temperature_2m !== 'number' ||
      !Number.isFinite(current.temperature_2m) ||
      typeof current.weather_code !== 'number' ||
      !Number.isFinite(current.weather_code)
    ) {
      throw new Error('Invalid weather response');
    }

    const isDay = current.is_day !== 0;
    const { condition, description } = resolveWmoWeather(
      current.weather_code,
      isDay,
    );

    return {
      temperature: Math.round(current.temperature_2m),
      condition,
      description,
    };
  } finally {
    window.clearTimeout(timeoutId);
    signal?.removeEventListener('abort', handleExternalAbort);
  }
}
