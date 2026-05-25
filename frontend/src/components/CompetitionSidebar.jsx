export function CompetitionSidebar({
  competitions,
  loading,
  selectedCompetitionCode,
  onSelect,
}) {
  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <p className="sidebar-kicker">Competicoes</p>
        <h2>Campeonatos</h2>
      </div>

      {loading ? <div className="sidebar-state">Carregando campeonatos...</div> : null}

      {!loading ? (
        <nav className="competition-nav">
          {competitions.map((competition) => (
            <button
              key={competition.id}
              type="button"
              className={
                competition.code === selectedCompetitionCode
                  ? "competition-button competition-button-active"
                  : "competition-button"
              }
              onClick={() => onSelect(competition)}
            >
              <span className="competition-name">{competition.name}</span>
              <span className="competition-meta">
                {competition.area?.name || "Internacional"}
              </span>
            </button>
          ))}
        </nav>
      ) : null}
    </aside>
  );
}
