import { useEffect, useState } from 'react';
import { fetchCurrentWeather, type WeatherSnapshot } from '@/entities/weather';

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
      },
    );
  });
}

export function useWeather(): WeatherSnapshot | null {
  const [weather, setWeather] = useState<WeatherSnapshot | null>(null);

  useEffect(() => {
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
