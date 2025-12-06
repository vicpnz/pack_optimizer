// File: web/ui/src/App.js

import React, { useState, useEffect } from 'react';
import PackSizesConfig from './components/PackSizesConfig';
import Calculator from './components/Calculator';
import Results from './components/Results';
import { packOptimizerAPI } from './api/packOptimizer';
import './App.css';

function App() {
  const [packSizes, setPackSizes] = useState([250, 500, 1000, 2000, 5000]);
  const [result, setResult] = useState(null);
  const [items, setItems] = useState(null);
  const [loading, setLoading] = useState(false);
  const [serverStatus, setServerStatus] = useState('checking');

  // Check server health on mount
  useEffect(() => {
    checkServerHealth();
  }, []);

  const checkServerHealth = async () => {
    try {
      const health = await packOptimizerAPI.healthCheck();
      setServerStatus('connected');
      console.log('Server health:', health);
    } catch (error) {
      setServerStatus('disconnected');
      console.error('Server health check failed:', error);
    }
  };

  const handleCalculate = async (itemsCount, sizes) => {
    setLoading(true);
    setResult(null);
    
    try {
      const response = await packOptimizerAPI.calculate(itemsCount, sizes);
      setResult(response.result);
      setItems(itemsCount);
    } catch (error) {
      console.error('Calculation error:', error);
      throw error;
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="app">
      <header className="app-header">
        <h1>Pack Optimizer</h1>
        <div className={`server-status ${serverStatus}`}>
          {serverStatus === 'checking' && '⏳ Checking server...'}
          {serverStatus === 'connected' && '✓ Server connected'}
          {serverStatus === 'disconnected' && '✕ Server disconnected'}
        </div>
      </header>

      <main className="app-main">
        <div className="container">
          <PackSizesConfig 
            packSizes={packSizes}
            onPackSizesChange={setPackSizes}
          />

          <div className="divider"></div>

          <Calculator
            packSizes={packSizes}
            onCalculate={handleCalculate}
            loading={loading}
          />

          {result && (
            <Results result={result} items={items} />
          )}
        </div>
      </main>

      <footer className="app-footer">
        <p>Pack Optimizer API - Calculating optimal pack combinations</p>
      </footer>
    </div>
  );
}

export default App;