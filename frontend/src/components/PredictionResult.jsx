export function PredictionResult({ result }) {
  return (
    <section className="result">
      <div className="result-header">
        <h2>Resultado</h2>
        <span className="badge">Probabilidades</span>
      </div>

      <div className="teams-grid">
        <TeamProbabilityCard name={result.teamAName} value={result.teamA} tone="home" />
        <TeamProbabilityCard name={result.teamBName} value={result.teamB} tone="away" />
      </div>

      <ProbabilityBar
        teamAName={result.teamAName}
        teamAValue={result.teamA}
        teamBName={result.teamBName}
        teamBValue={result.teamB}
      />
    </section>
  );
}

function TeamProbabilityCard({ name, value, tone }) {
  return (
    <article className={`team-card team-card-${tone}`}>
      <p className="team-name">{name}</p>
      <strong className="team-probability">{formatProbability(value)}</strong>
    </article>
  );
}

function ProbabilityBar({ teamAName, teamAValue, teamBName, teamBValue }) {
  return (
    <div className="probability-section">
      <div className="probability-labels">
        <span>{teamAName}</span>
        <span>{teamBName}</span>
      </div>

      <div className="probability-bar" aria-label="Barra de probabilidade">
        <div className="probability-bar-team-a" style={{ width: `${teamAValue * 100}%` }} />
        <div className="probability-bar-team-b" style={{ width: `${teamBValue * 100}%` }} />
      </div>

      <div className="probability-values">
        <span>{formatProbability(teamAValue)}</span>
        <span>{formatProbability(teamBValue)}</span>
      </div>
    </div>
  );
}

function formatProbability(value) {
  return `${(value * 100).toFixed(2)}%`;
}
