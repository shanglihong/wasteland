import React from 'react';
import { SearchBar } from '@/features/search';
import { ClockWidget } from '@/widgets/clock';
import './HomePage.css';

export const HomePage: React.FC = () => {
  return (
    <main className="home-page">
      <div className="home-ambient-glow" aria-hidden="true" />

      <section className="home-search-stage" aria-label="搜索区域">
        <ClockWidget />
        <SearchBar />
      </section>
    </main>
  );
};
