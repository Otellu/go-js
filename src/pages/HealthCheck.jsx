import React, { useState, useEffect, useCallback } from 'react';
import { API_URL, isCodespaces } from '../config/api.js';

function HealthCheck() {
  const [healthData, setHealthData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [lastChecked, setLastChecked] = useState(null);

  const fetchHealth = useCallback(async () => {
    setLoading(true);
    setError(null);
    
    try {
      const startTime = performance.now();
      const response = await fetch(`${API_URL}/api/health`, {
        credentials: isCodespaces ? 'omit' : 'include',
      });
      const endTime = performance.now();
      
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      
      const data = await response.json();
      data.frontendResponseTime = Math.round(endTime - startTime);
      
      setHealthData(data);
      setLastChecked(new Date());
      setError(null);
    } catch (err) {
      setError(err.message);
      setHealthData(null);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchHealth();
    
    if (autoRefresh) {
      const interval = setInterval(fetchHealth, 5000);
      return () => clearInterval(interval);
    }
  }, [fetchHealth, autoRefresh]);

  const getStatusIcon = (status) => {
    return status === 'connected' || status === 'healthy' ? '✅' : '❌';
  };

  const getStatusClass = (status) => {
    return status === 'connected' || status === 'healthy' 
      ? 'text-green-600' 
      : 'text-red-600';
  };

  return (
    <div className="container mx-auto px-4 py-8 max-w-4xl">
      <div className="bg-white rounded-lg shadow-lg p-6">
        <div className="flex justify-between items-center mb-6">
          <h1 className="text-3xl font-bold text-gray-800">System Health Check</h1>
          <div className="flex gap-4 items-center">
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                checked={autoRefresh}
                onChange={(e) => setAutoRefresh(e.target.checked)}
                className="rounded"
              />
              <span className="text-sm">Auto-refresh (5s)</span>
            </label>
            <button
              onClick={fetchHealth}
              disabled={loading}
              className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 disabled:opacity-50"
            >
              {loading ? 'Checking...' : 'Refresh'}
            </button>
          </div>
        </div>

        {error && (
          <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
            <strong>Error:</strong> {error}
            <p className="text-sm mt-1">Backend service may be down or unreachable.</p>
          </div>
        )}

        {healthData && (
          <div className="space-y-6">
            {/* Overall Status */}
            <div className="border-b pb-4">
              <h2 className="text-xl font-semibold mb-3">Overall Status</h2>
              <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                <div>
                  <span className="text-gray-600 text-sm">Service:</span>
                  <p className={`font-medium ${getStatusClass(healthData.status)}`}>
                    {getStatusIcon(healthData.status)} {healthData.service || 'Unknown'}
                  </p>
                </div>
                <div>
                  <span className="text-gray-600 text-sm">Status:</span>
                  <p className={`font-medium ${getStatusClass(healthData.status)}`}>
                    {healthData.status || 'Unknown'}
                  </p>
                </div>
                <div>
                  <span className="text-gray-600 text-sm">Version:</span>
                  <p className="font-medium">{healthData.version || 'Unknown'}</p>
                </div>
              </div>
            </div>

            {/* Database Status */}
            {healthData.database && (
              <div className="border-b pb-4">
                <h2 className="text-xl font-semibold mb-3">Database</h2>
                <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                  <div>
                    <span className="text-gray-600 text-sm">Status:</span>
                    <p className={`font-medium ${getStatusClass(healthData.database.status)}`}>
                      {getStatusIcon(healthData.database.status)} {healthData.database.status}
                    </p>
                  </div>
                  <div>
                    <span className="text-gray-600 text-sm">Type:</span>
                    <p className="font-medium">{healthData.database.type}</p>
                  </div>
                  <div>
                    <span className="text-gray-600 text-sm">Response Time:</span>
                    <p className="font-medium">{healthData.database.responseTime}ms</p>
                  </div>
                </div>
              </div>
            )}

            {/* Response Times */}
            <div className="border-b pb-4">
              <h2 className="text-xl font-semibold mb-3">Performance</h2>
              <div className="grid grid-cols-2 md:grid-cols-3 gap-4">
                <div>
                  <span className="text-gray-600 text-sm">Backend Response:</span>
                  <p className="font-medium">{healthData.responseTime || 0}ms</p>
                </div>
                <div>
                  <span className="text-gray-600 text-sm">Frontend Response:</span>
                  <p className="font-medium">{healthData.frontendResponseTime || 0}ms</p>
                </div>
                <div>
                  <span className="text-gray-600 text-sm">API URL:</span>
                  <p className="font-medium text-xs break-all">{API_URL}</p>
                </div>
              </div>
            </div>

            {/* Timestamps */}
            <div>
              <h2 className="text-xl font-semibold mb-3">Timestamps</h2>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <span className="text-gray-600 text-sm">Server Time:</span>
                  <p className="font-medium">
                    {healthData.time ? new Date(healthData.time).toLocaleString() : 'Unknown'}
                  </p>
                </div>
                <div>
                  <span className="text-gray-600 text-sm">Last Checked:</span>
                  <p className="font-medium">
                    {lastChecked ? lastChecked.toLocaleString() : 'Never'}
                  </p>
                </div>
              </div>
            </div>
          </div>
        )}

        {!loading && !error && !healthData && (
          <div className="text-center py-8 text-gray-500">
            No health data available. Click refresh to check system status.
          </div>
        )}
      </div>
    </div>
  );
}

export default HealthCheck;