export function MatchList({
  competition,
  payload,
  loading,
  onSelectMatch,
  selectedMatchId,
}) {
  const matches = payload?.matches || [];
  const currentMatchday =
    payload?.competition?.currentSeason?.currentMatchday || payload?.filters?.matchday;

  return (
    <section className="panel">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">{competition?.area?.name || "Campeonato"}</p>
          <h2>{competition?.name || "Selecione um campeonato"}</h2>
        </div>
        {currentMatchday ? <span className="round-pill">Rodada {currentMatchday}</span> : null}
      </div>

      {loading ? <div className="panel-state">Carregando jogos da rodada...</div> : null}

      {!loading && matches.length === 0 ? (
        <div className="panel-state">Nenhum jogo encontrado para a rodada atual.</div>
      ) : null}

      {!loading && matches.length > 0 ? (
        <div className="match-list">
          {matches.map((match) => (
            <button
              key={match.id}
              type="button"
              onClick={() => onSelectMatch(match)}
              className={
                match.id === selectedMatchId ? "match-card match-card-active" : "match-card"
              }
            >
              <div className="match-card-top">
                <span className="match-status">{formatStatus(match.status)}</span>
                <span className="match-date">{formatDate(match.utcDate)}</span>
              </div>

              <div className="match-card-body">
                <div className="team-line">
                  <strong>{match.homeTeam.shortName || match.homeTeam.name}</strong>
                  <span>{renderScore(match.score?.fullTime?.home)}</span>
                </div>

                <div className="team-line">
                  <strong>{match.awayTeam.shortName || match.awayTeam.name}</strong>
                  <span>{renderScore(match.score?.fullTime?.away)}</span>
                </div>
              </div>
            </button>
          ))}
        </div>
      ) : null}
    </section>
  );
}

function formatDate(value) {
  if (!value) {
    return "Data indisponivel";
  }

  return new Intl.DateTimeFormat("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

function renderScore(value) {
  if (value === null || value === undefined) {
    return "-";
  }

  return value;
}

function formatStatus(status) {
  const labels = {
    SCHEDULED: "Agendado",
    TIMED: "Agendado",
    IN_PLAY: "Ao vivo",
    PAUSED: "Intervalo",
    FINISHED: "Encerrado",
    POSTPONED: "Adiado",
    SUSPENDED: "Suspenso",
    CANCELED: "Cancelado",
  };

  return labels[status] || status;
}
