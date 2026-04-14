import { useState } from "react";
import { PredictionForm } from "./components/PredictionForm";
import { PredictionResult } from "./components/PredictionResult";

export default function App() {
  const [result, setResult] = useState(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handlePredictionSubmit({ teamA, teamB }) {
    setLoading(true);
    setError("");
    setResult(null);

    try {
      const response = await fetch(`/prediction?teamA=${teamA}&teamB=${teamB}`);
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Erro ao calcular previsao");
      }

      setResult(data);
    } catch (requestError) {
      setError(requestError.message || "Erro inesperado ao calcular previsao");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="app">
      <section className="card">
        <div className="hero">
          <p className="eyebrow">Brasileirao Serie A</p>
          <h1>Previsao de Partida</h1>
          <p className="subtitle">
            Informe os IDs de dois times para calcular a probabilidade de vitoria.
          </p>
        </div>

        <PredictionForm onSubmit={handlePredictionSubmit} loading={loading} />

        {error ? <div className="error-box">{error}</div> : null}

        {loading ? <div className="loading-box">Calculando previsao...</div> : null}

        {result ? <PredictionResult result={result} /> : null}
      </section>
    </main>
  );
}
