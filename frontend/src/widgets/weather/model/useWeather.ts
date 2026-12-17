import { useEffect, useState } from 'react';
import { fetchCurrentWeather, type WeatherSnapshot } from '@/entities/weather';

const WEATHER_CACHE_TTL_MS = 10 * 60 * 1000;

interface CachedWeatherEntry {
  snapshot: WeatherSnapshot;
  fetchedAt: number;
}

let cachedWeatherEntry: CachedWeatherEntry | null = null;

function readFreshWeatherSnapshot(): WeatherSnapshot | null {
  if (!cachedWeatherEntry) {
    return null;
  }
  if (Date.now() - cachedWeatherEntry.fetchedAt >= WEATHER_CACHE_TTL_MS) {
    cachedWeatherEntry = null;
    return null;
  }
  return cachedWeatherEntry.snapshot;
}

function requestBrowserPosition(): Promise<GeolocationCoordinates> {
  return new Promise((resolve, reject) => {
    if (typeof navigator === 'undefined' || !('geolocation' in navigator)) {
      reject(new Error('Geolocation unavailable'));
      return;
    }

    navigator.geolocation.getCurrentPosition(
      (position) => resolve(position.coords),
      (error) => reject(error),
      {
        enableHighAccuracy: false,
        timeout: 6000,
        maximumAge: WEATHER_CACHE_TTL_MS,
      },
    );
  });
}

export function useWeather(): WeatherSnapshot | null {
  const [weather, setWeather] = useState<WeatherSnapshot | null>(() =>
    readFreshWeatherSnapshot(),
  );

  useEffect(() => {
    const freshSnapshot = readFreshWeatherSnapshot();
    if (freshSnapshot) {
      setWeather(freshSnapshot);
      return;
    }

    let active = true;
    const controller = new AbortController();

    const loadOnce = async () => {
      try {
        const coords = await requestBrowserPosition();
        if (!active) {
          return;
        }
        const snapshot = await fetchCurrentWeather(
          coords.latitude,
          coords.longitude,
          controller.signal,
        );
        cachedWeatherEntry = {
          snapshot,
          fetchedAt: Date.now(),
        };
        if (active) {
          setWeather(snapshot);
        }
      } catch {
        // 未授权定位或查询失败时静默不展示
      }
    };

    void loadOnce();

    return () => {
      active = false;
      controller.abort();
    };
  }, []);

  return weather;
}
