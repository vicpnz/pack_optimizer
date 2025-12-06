// File: web/ui/src/api/packOptimizer.js

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

export const packOptimizerAPI = {
  // Calculate optimal packs
  calculate: async (items, packSizes) => {
    const response = await fetch(`${API_BASE_URL}/api/calculate`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        items: parseInt(items),
        pack_sizes: packSizes,
      }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || 'Calculation failed');
    }

    return response.json();
  },

  // Health check
  healthCheck: async () => {
    const response = await fetch(`${API_BASE_URL}/api/health`);
    return response.json();
  },
};