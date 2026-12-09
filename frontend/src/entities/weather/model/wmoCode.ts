import type { WeatherCondition } from './types';

interface WmoDescription {
  condition: WeatherCondition;
  description: string;
}

export function resolveWmoWeather(
  code: number,
  isDay: boolean,
): WmoDescription {
  switch (code) {
    case 0:
      return {
        condition: isDay ? 'clear-day' : 'clear-night',
        description: '晴',
      };
    case 1:
      return {
        condition: isDay ? 'partly-cloudy-day' : 'partly-cloudy-night',
        description: '大部晴朗',
      };
    case 2:
      return {
        condition: isDay ? 'partly-cloudy-day' : 'partly-cloudy-night',
        description: '多云',
      };
    case 3:
      return { condition: 'cloudy', description: '阴' };
    case 45:
    case 48:
      return { condition: 'fog', description: '有雾' };
    case 51:
    case 53:
    case 55:
      return { condition: 'rain', description: '毛毛雨' };
    case 56:
    case 57:
      return { condition: 'rain', description: '冻毛毛雨' };
    case 61:
      return { condition: 'rain', description: '小雨' };
    case 63:
      return { condition: 'rain', description: '中雨' };
    case 65:
      return { condition: 'rain', description: '大雨' };
    case 66:
    case 67:
      return { condition: 'rain', description: '冻雨' };
    case 71:
      return { condition: 'snow', description: '小雪' };
    case 73:
      return { condition: 'snow', description: '中雪' };
    case 75:
      return { condition: 'snow', description: '大雪' };
    case 77:
      return { condition: 'snow', description: '霰' };
    case 80:
    case 81:
    case 82:
      return { condition: 'rain', description: '阵雨' };
    case 85:
    case 86:
      return { condition: 'snow', description: '阵雪' };
    case 95:
      return { condition: 'thunderstorm', description: '雷阵雨' };
    case 96:
    case 99:
      return { condition: 'thunderstorm', description: '雷雨伴冰雹' };
    default:
      return { condition: 'cloudy', description: '多云' };
  }
}
