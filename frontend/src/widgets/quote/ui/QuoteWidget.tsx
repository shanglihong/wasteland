import React, { useState } from 'react';
import { FREEDOM_QUOTES } from '../config/freedomQuotes';
import './QuoteWidget.css';

function getRandomQuoteIndex(): number {
  return Math.floor(Math.random() * FREEDOM_QUOTES.length);
}

export const QuoteWidget: React.FC = () => {
  const [quoteIndex, setQuoteIndex] = useState<number>(getRandomQuoteIndex);

  const currentQuote = FREEDOM_QUOTES[quoteIndex];

  const handleNextQuote = () => {
    setQuoteIndex((prev) => (prev + 1) % FREEDOM_QUOTES.length);
  };

  return (
    <button
      type="button"
      className="quote-widget"
      onClick={handleNextQuote}
      title="点击换一句"
      aria-label={`${currentQuote.text} —— ${currentQuote.source}，点击切换下一句`}
    >
      <span key={quoteIndex} className="quote-widget-content">
        <span className="quote-widget-text">“{currentQuote.text}”</span>
        <span className="quote-widget-source">—— {currentQuote.source}</span>
      </span>
    </button>
  );
};
