export type WeatherCondition =
  | 'clear-day'
  | 'clear-night'
  | 'partly-cloudy-day'
  | 'partly-cloudy-night'
  | 'cloudy'
  | 'fog'
  | 'rain'
  | 'thunderstorm'
  | 'snow';

export interface WeatherSnapshot {
  temperature: number;
  condition: WeatherCondition;
  description: string;
}
