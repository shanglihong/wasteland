import React from 'react';
import './HomePage.css';

const TECH_STACK = [
  'React 18',
  'TypeScript',
  'Vite',
  'React Router',
  'Redux Toolkit',
  'FSD Architecture',
];

export const HomePage: React.FC = () => {
  return (
    <main className="home-page">
      <section className="home-card">
        <span className="home-badge">Frontend Ready</span>
        <h1 className="home-title">Wasteland</h1>
        <p className="home-description">
          前端工程已完成初始化，采用 React 全家桶与 Feature-Sliced Design 分层架构。
        </p>
        <ul className="home-stack" aria-label="技术栈">
          {TECH_STACK.map((item) => (
            <li key={item} className="home-stack-item">
              {item}
            </li>
          ))}
        </ul>
      </section>
    </main>
  );
};
