import { useState } from "react";

const tabs = [
  { id: "statistics", label: "Estatisticas da partida" },
  { id: "lineups", label: "Escalacoes do time" },
];

export function MatchDetailPage({ match, onBack }) {
  const [activeTab, setActiveTab] = useState("statistics");

  return (
    <main className="detail-page">
      <header className="detail-page-header">
        <button type="button" className="back-button" onClick={onBack}>
          Voltar
        </button>

        <div>
          <p className="eyebrow">Match Centre</p>
          <h1>
            {match.homeTeam.name} x {match.awayTeam.name}
          </h1>
          <p className="subtitle">
            {match.competition?.name || "Competicao"} · Rodada {match.matchday || "-"} ·{" "}
            {formatDateTime(match.utcDate)}
          </p>
        </div>
      </header>

      <nav className="detail-tabs">
        {tabs.map((tab) => (
          <button
            key={tab.id}
            type="button"
            className={activeTab === tab.id ? "detail-tab detail-tab-active" : "detail-tab"}
            onClick={() => setActiveTab(tab.id)}
          >
            {tab.label}
          </button>
        ))}
      </nav>

      {activeTab === "statistics" ? <StatisticsTab match={match} /> : null}
      {activeTab === "lineups" ? <LineupsTab match={match} /> : null}

      <MatchEvents match={match} />
    </main>
  );
}

function StatisticsTab({ match }) {
  const homeStats = match.homeTeam.statistics || {};
  const awayStats = match.awayTeam.statistics || {};

  const items = [
    ["Posse de bola", homeStats.ball_possession, awayStats.ball_possession, "%"],
    ["Chutes", homeStats.shots, awayStats.shots, ""],
    ["Chutes no gol", homeStats.shots_on_goal, awayStats.shots_on_goal, ""],
    ["Chutes para fora", homeStats.shots_off_goal, awayStats.shots_off_goal, ""],
    ["Escanteios", homeStats.corner_kicks, awayStats.corner_kicks, ""],
    ["Faltas", homeStats.fouls, awayStats.fouls, ""],
    ["Cartoes amarelos", homeStats.yellow_cards, awayStats.yellow_cards, ""],
    ["Cartoes vermelhos", homeStats.red_cards, awayStats.red_cards, ""],
  ];

  return (
    <section className="detail-content">
      <div className="stats-board">
        <div className="stats-head">
          <strong>{match.homeTeam.shortName || match.homeTeam.name}</strong>
          <strong>Estatistica</strong>
          <strong>{match.awayTeam.shortName || match.awayTeam.name}</strong>
        </div>

        {items.map(([label, homeValue, awayValue, suffix]) => (
          <div key={label} className="stats-row">
            <span>{formatStat(homeValue, suffix)}</span>
            <span className="stats-label">{label}</span>
            <span>{formatStat(awayValue, suffix)}</span>
          </div>
        ))}
      </div>
    </section>
  );
}

function LineupsTab({ match }) {
  return (
    <section className="detail-content lineup-layout">
      <div className="lineup-column">
        <CoachCard team={match.homeTeam} />
        <PlayerSection title="Titulares" players={match.homeTeam.lineup} />
        <PlayerSection title="Reservas" players={match.homeTeam.bench} />
      </div>

      <div className="pitch-wrapper">
        <div className="pitch">
          <div className="pitch-half">
            <PitchTeam players={match.homeTeam.lineup} tone="home" />
          </div>
          <div className="pitch-divider" />
          <div className="pitch-half">
            <PitchTeam players={match.awayTeam.lineup} tone="away" reverse />
          </div>
        </div>
      </div>

      <div className="lineup-column">
        <CoachCard team={match.awayTeam} />
        <PlayerSection title="Titulares" players={match.awayTeam.lineup} />
        <PlayerSection title="Reservas" players={match.awayTeam.bench} />
      </div>
    </section>
  );
}

function MatchEvents({ match }) {
  const events = buildEvents(match);

  return (
    <section className="detail-content events-section">
      <div className="panel-header">
        <div>
          <p className="panel-kicker">Eventos</p>
          <h2>Linha do tempo da partida</h2>
        </div>
      </div>

      {events.length === 0 ? <div className="panel-state">Sem eventos disponiveis para esta partida.</div> : null}

      {events.length > 0 ? (
        <div className="events-list">
          {events.map((event, index) => (
            <article key={`${event.type}-${event.minute}-${index}`} className="event-card">
              <div className="event-minute">
                {event.minute}
                {event.injuryTime ? `+${event.injuryTime}` : ""}
                '
              </div>
              <div className="event-content">
                <strong>{event.title}</strong>
                <p>{event.description}</p>
              </div>
              <span className="event-team">{event.teamName}</span>
            </article>
          ))}
        </div>
      ) : null}
    </section>
  );
}

function CoachCard({ team }) {
  return (
    <div className="coach-card">
      <span className="details-label">Tecnico</span>
      <strong>{team.coach?.name || "Indisponivel"}</strong>
      <p>
        {team.name} · Formacao {team.formation || "N/D"}
      </p>
    </div>
  );
}

function PlayerSection({ title, players }) {
  return (
    <section className="player-section">
      <h3>{title}</h3>
      <div className="player-list">
        {players && players.length > 0 ? (
          players.map((player) => (
            <div key={`${title}-${player.id}-${player.name}`} className="player-item">
              <span className="player-number">{player.shirtNumber ?? "-"}</span>
              <div>
                <strong>{player.name}</strong>
                <p>{player.position || "Posicao indisponivel"}</p>
              </div>
            </div>
          ))
        ) : (
          <div className="panel-state">Sem dados disponiveis.</div>
        )}
      </div>
    </section>
  );
}

function PitchTeam({ players, tone, reverse = false }) {
  const rows = buildPitchRows(players, reverse);

  return (
    <div className="pitch-team">
      {rows.map((row, rowIndex) => (
        <div key={`${tone}-row-${rowIndex}`} className="pitch-row">
          {row.map((player) => (
            <div
              key={`${tone}-${player.id}-${player.name}`}
              className={tone === "home" ? "pitch-player pitch-player-home" : "pitch-player pitch-player-away"}
            >
              <span>{player.shirtNumber ?? "-"}</span>
              <strong>{shortenName(player.name)}</strong>
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}

function formatStat(value, suffix) {
  if (value === null || value === undefined) {
    return "-";
  }

  return `${value}${suffix}`;
}

function formatDateTime(value) {
  if (!value) {
    return "Data indisponivel";
  }

  return new Intl.DateTimeFormat("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value));
}

function shortenName(name) {
  const parts = (name || "").trim().split(" ");
  if (parts.length <= 1) {
    return name;
  }

  return `${parts[0]} ${parts[parts.length - 1]}`;
}

function buildPitchRows(players = [], reverse = false) {
  const goalkeepers = players.filter((player) => player.position === "GOALKEEPER");
  const defenders = players.filter((player) => player.position === "DEFENDER");
  const midfielders = players.filter((player) => player.position === "MIDFIELDER");
  const attackers = players.filter(
    (player) => player.position === "ATTACKER" || player.position === "OFFENCE"
  );
  const unknown = players.filter(
    (player) =>
      !["GOALKEEPER", "DEFENDER", "MIDFIELDER", "ATTACKER", "OFFENCE"].includes(player.position)
  );

  const rows = [goalkeepers, defenders, midfielders, attackers, unknown].filter(
    (row) => row.length > 0
  );

  if (reverse) {
    rows.reverse();
  }

  return rows;
}

function buildEvents(match) {
  const goals = (match.goals || []).map((goal) => ({
    type: "goal",
    minute: goal.minute,
    injuryTime: goal.injuryTime,
    teamName: goal.team?.name || "Time",
    title: "Gol",
    description: `${goal.scorer?.name || "Jogador"}${goal.assist?.name ? ` · Assistencia: ${goal.assist.name}` : ""}`,
  }));

  const bookings = (match.bookings || []).map((booking) => ({
    type: "booking",
    minute: booking.minute,
    injuryTime: booking.injuryTime,
    teamName: booking.team?.name || "Time",
    title: formatCard(booking.card),
    description: booking.player?.name || "Jogador",
  }));

  const substitutions = (match.substitutions || []).map((substitution) => ({
    type: "substitution",
    minute: substitution.minute,
    injuryTime: substitution.injuryTime,
    teamName: substitution.team?.name || "Time",
    title: "Substituicao",
    description: `Sai ${substitution.playerOut?.name || "Jogador"} · Entra ${substitution.playerIn?.name || "Jogador"}`,
  }));

  return [...goals, ...bookings, ...substitutions].sort((a, b) => a.minute - b.minute);
}

function formatCard(card) {
  const labels = {
    YELLOW_CARD: "Cartao amarelo",
    RED_CARD: "Cartao vermelho",
    YELLOW_RED_CARD: "Segundo amarelo",
  };

  return labels[card] || card || "Cartao";
}
