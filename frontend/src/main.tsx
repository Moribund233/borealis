import React from 'react';
import ReactDOM from 'react-dom/client';
import './index.css';
import App from './App';
import { AppearanceProvider } from './appearance/AppearanceProvider';
import { LocaleProvider } from './i18n/LocaleProvider';

const root = ReactDOM.createRoot(
  document.getElementById('root') as HTMLElement
);
root.render(
  <React.StrictMode>
    <LocaleProvider>
      <AppearanceProvider>
        <App />
      </AppearanceProvider>
    </LocaleProvider>
  </React.StrictMode>
);
