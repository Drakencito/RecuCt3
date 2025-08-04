// FRONTEND - React Component (src/components/CodeAnalyzer.jsx)
import React, { useState } from 'react';
import './CodeAnalyzer.css';

const CodeAnalyzer = () => {
  const [code, setCode] = useState(`private class inter {
    int x = 5;
    int a = 20;
    int b = 30;
    int c = 10;
    int d = 5;
    x = a + b / c * d;
}`);
  
  const [result, setResult] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const analyzeCode = async () => {
    setLoading(true);
    setError('');
    
    try {
      const response = await fetch('http://localhost:8080/api/analyze', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ code }),
      });

      if (!response.ok) {
        throw new Error('Error al analizar el código');
      }

      const data = await response.json();
      setResult(data);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const clearCode = () => {
    setCode('');
    setResult(null);
    setError('');
  };

  return (
    <div className="analyzer-container">
      <h1>Analizador de Código Intermedio</h1>
      
      <div className="input-section">
        <label htmlFor="code-input">Código a Analizar:</label>
        <textarea
          id="code-input"
          value={code}
          onChange={(e) => setCode(e.target.value)}
          placeholder="Ingresa tu código aquí..."
          className="code-textarea"
        />
        
        <div className="button-group">
          <button 
            onClick={analyzeCode} 
            disabled={loading || !code.trim()}
            className="analyze-btn"
          >
            {loading ? 'Analizando...' : 'Analizar Código'}
          </button>
          <button onClick={clearCode} className="clear-btn">
            Limpiar
          </button>
        </div>
      </div>

      {error && (
        <div className="error-message">
          <p>Error: {error}</p>
        </div>
      )}

      {result && (
        <div className="results-section">
          <div className="variables-section">
            <h3>Variables Declaradas</h3>
            <div className="table-container">
              <table className="variables-table">
                <thead>
                  <tr>
                    <th>Variable</th>
                    <th>Tipo</th>
                    <th>Valor</th>
                  </tr>
                </thead>
                <tbody>
                  {result.variables?.map((variable, index) => (
                    <tr key={index}>
                      <td>{variable.name}</td>
                      <td>{variable.type}</td>
                      <td>{variable.value}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="operations-section">
            <h3>Análisis de Operaciones</h3>
            <div className="table-container">
              <table className="operations-table">
                <thead>
                  <tr>
                    <th>Operador</th>
                    <th>Arg_1</th>
                    <th>Arg_2</th>
                    <th>Resultado</th>
                  </tr>
                </thead>
                <tbody>
                  {result.operations?.map((operation, index) => (
                    <tr key={index}>
                      <td>{operation.operator}</td>
                      <td>{operation.arg1}</td>
                      <td>{operation.arg2}</td>
                      <td>{operation.result}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {result.finalResult && (
            <div className="final-result">
              <h3>Resultado Final</h3>
              <p className="result-value">{result.finalResult}</p>
            </div>
          )}
        </div>
      )}
    </div>
  );
};

export default CodeAnalyzer;
