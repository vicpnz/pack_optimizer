// File: web/ui/src/components/Results.js

import React from 'react';
import './Results.css';

function Results({ result, items }) {
  if (!result) {
    return null;
  }

  const resultEntries = Object.entries(result).sort((a, b) => parseInt(a[0]) - parseInt(b[0]));
  const totalPacks = resultEntries.reduce((sum, [, quantity]) => sum + quantity, 0);
  const totalItems = resultEntries.reduce((sum, [size, quantity]) => sum + (parseInt(size) * quantity), 0);

  return (
    <div className="results">
      <h2>Results</h2>
      
      <div className="results-summary">
        <div className="summary-item">
          <span className="summary-label">Items Requested:</span>
          <span className="summary-value">{items}</span>
        </div>
        <div className="summary-item">
          <span className="summary-label">Total Packs:</span>
          <span className="summary-value">{totalPacks}</span>
        </div>
        <div className="summary-item">
          <span className="summary-label">Total Items Sent:</span>
          <span className="summary-value">{totalItems}</span>
        </div>
      </div>

      <div className="results-grid">
        {resultEntries.map(([packSize, quantity]) => (
          <div key={packSize} className="result-item">
            <div className="result-pack-size">Pack Size: {packSize}</div>
            <div className="result-quantity">Quantity: {quantity}</div>
          </div>
        ))}
      </div>
    </div>
  );
}

export default Results;