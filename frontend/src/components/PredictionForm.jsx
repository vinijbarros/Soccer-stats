import { useState } from "react";

export function PredictionForm({ onSubmit, loading }) {
  const [teamA, setTeamA] = useState("");
  const [teamB, setTeamB] = useState("");

  function handleSubmit(event) {
    event.preventDefault();
    onSubmit({ teamA, teamB });
  }

  return (
    <form onSubmit={handleSubmit} className="form">
      <label>
        Team A
        <input
          type="number"
          min="1"
          value={teamA}
          onChange={(event) => setTeamA(event.target.value)}
          placeholder="ID do time A"
          required
          disabled={loading}
        />
      </label>

      <label>
        Team B
        <input
          type="number"
          min="1"
          value={teamB}
          onChange={(event) => setTeamB(event.target.value)}
          placeholder="ID do time B"
          required
          disabled={loading}
        />
      </label>

      <button type="submit" disabled={loading}>
        {loading ? "Calculando..." : "Calcular"}
      </button>
    </form>
  );
}
