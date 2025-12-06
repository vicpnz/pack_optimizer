// File: web/ui/src/components/PackSizesConfig.js

import React, { useState } from 'react';
import './PackSizesConfig.css';

function PackSizesConfig({ packSizes, onPackSizesChange }) {
  const [newPackSize, setNewPackSize] = useState('');

  const handleAddPackSize = () => {
    const size = parseInt(newPackSize);
    if (size > 0 && !packSizes.includes(size)) {
      onPackSizesChange([...packSizes, size].sort((a, b) => a - b));
      setNewPackSize('');
    }
  };

  const handleRemovePackSize = (sizeToRemove) => {
    onPackSizesChange(packSizes.filter(size => size !== sizeToRemove));
  };

  const handleKeyPress = (e) => {
    if (e.key === 'Enter') {
      handleAddPackSize();
    }
  };

  return (
    <div className="pack-sizes-config">
      <h2>Pack Sizes Configuration</h2>
      
      <div className="pack-sizes-list">
        {packSizes.map((size) => (
          <div key={size} className="pack-size-item">
            <span className="pack-size-value">{size}</span>
            <button
              className="remove-btn"
              onClick={() => handleRemovePackSize(size)}
              title="Remove pack size"
            >
              ✕
            </button>
          </div>
        ))}
      </div>

      <div className="add-pack-size">
        <input
          type="number"
          value={newPackSize}
          onChange={(e) => setNewPackSize(e.target.value)}
          onKeyPress={handleKeyPress}
          placeholder="Enter pack size"
          min="1"
        />
        <button onClick={handleAddPackSize}>+ Add Pack Size</button>
      </div>
    </div>
  );
}

export default PackSizesConfig;