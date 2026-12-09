import React from 'react';
import { SearchBar } from '@/features/search';
import { ClockWidget } from '@/widgets/clock';
import { QuoteWidget } from '@/widgets/quote';
import './HomePage.css';

export const HomePage: React.FC = () => {
  return (
    <main className="home-page">
      <div className="home-ambient-glow" aria-hidden="true" />

      <section className="home-search-stage" aria-label="搜索区域">
        <ClockWidget />
        <SearchBar />
      </section>

      <footer className="home-footer" aria-label="关于自由的句子">
        <QuoteWidget />
      </footer>
    </main>
  );
};
