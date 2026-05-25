export function MatchDetails({ match, loading, onOpenDetails }) {
  return (
    <aside className="panel details-panel">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">Detalhes</p>
          <h2>Partida</h2>
        </div>
      </div>

      {loading ? <div className="panel-state">Carregando detalhes da partida...</div> : null}

      {!loading && !match ? (
        <div className="panel-state">
          Clique em uma partida para ver mais informacoes sobre o confronto.
        </div>
      ) : null}

      {!loading && match ? (
        <div className="match-details">
          <div className="details-scoreboard">
            <div>
              <span className="details-label">Mandante</span>
              <strong>{match.homeTeam.name}</strong>
            </div>

            <div className="details-score">
              <strong>{renderScore(match.score?.fullTime?.home)}</strong>
              <span>x</span>
              <strong>{renderScore(match.score?.fullTime?.away)}</strong>
            </div>

            <div>
              <span className="details-label">Visitante</span>
              <strong>{match.awayTeam.name}</strong>
            </div>
          </div>

          <dl className="details-grid">
            <div>
              <dt>Status</dt>
              <dd>{match.status || "Indisponivel"}</dd>
            </div>
            <div>
              <dt>Rodada</dt>
              <dd>{match.matchday || "-"}</dd>
            </div>
            <div>
              <dt>Data</dt>
              <dd>{formatDateTime(match.utcDate)}</dd>
            </div>
            <div>
              <dt>Estadio</dt>
              <dd>{match.venue || "Indisponivel"}</dd>
            </div>
          </dl>

          <button type="button" className="details-button" onClick={() => onOpenDetails(match)}>
            Mais detalhes
          </button>
        </div>
      ) : null}
    </aside>
  );
}

function renderScore(value) {
  if (value === null || value === undefined) {
    return "-";
  }

  return value;
}

function formatDateTime(value) {
  if (!value) {
    return "Indisponivel";
  }

  return new Intl.DateTimeFormat("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}
