// File: web/ui/src/components/Calculator.js

import React, { useState } from 'react';
import './Calculator.css';

function Calculator({ packSizes, onCalculate, loading }) {
  const [items, setItems] = useState('');
  const [error, setError] = useState('');

  const handleCalculate = async () => {
    setError('');
    
    if (!items || parseInt(items) <= 0) {
      setError('Please enter a valid number of items (greater than 0)');
      return;
    }

    if (packSizes.length === 0) {
      setError('Please add at least one pack size');
      return;
    }

    try {
      await onCalculate(items, packSizes);
    } catch (err) {
      setError(err.message);
    }
  };

  const handleKeyPress = (e) => {
    if (e.key === 'Enter') {
      handleCalculate();
    }
  };

  return (
    <div className="calculator">
      <h2>Calculate Packs</h2>
      
      <div className="calculator-input">
        <label htmlFor="items">Number of Items:</label>
        <input
          id="items"
          type="number"
          value={items}
          onChange={(e) => setItems(e.target.value)}
          onKeyPress={handleKeyPress}
          placeholder="Enter number of items"
          min="1"
        />
      </div>

      {error && <div className="error-message">{error}</div>}

      <button 
        className="calculate-btn" 
        onClick={handleCalculate}
        disabled={loading}
      >
        {loading ? 'Calculating...' : 'Calculate'}
      </button>
    </div>
  );
}

export default Calculator;