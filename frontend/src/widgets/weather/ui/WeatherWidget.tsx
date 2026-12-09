import React from 'react';
import { WeatherIcon } from '@/entities/weather';
import { useWeather } from '../model/useWeather';
import './WeatherWidget.css';

export const WeatherWidget: React.FC = () => {
  const weather = useWeather();

  // 未授权定位或查询失败时不展示
  if (!weather) {
    return null;
  }

  return (
    <div
      className="weather-widget"
      role="group"
      title={`${weather.description} ${weather.temperature}°`}
      aria-label={`当前天气 ${weather.description} ${weather.temperature}度`}
    >
      <span className="weather-separator" aria-hidden="true">
        ·
      </span>
      <span className="weather-reading">
        <span className="weather-icon">
          <WeatherIcon condition={weather.condition} size={18} />
        </span>
        <span className="weather-temp">{weather.temperature}°</span>
      </span>
    </div>
  );
};
