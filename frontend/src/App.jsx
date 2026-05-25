import { useEffect, useState } from "react";
import { CompetitionSidebar } from "./components/CompetitionSidebar";
import { MatchList } from "./components/MatchList";
import { MatchDetails } from "./components/MatchDetails";
import { MatchDetailPage } from "./components/MatchDetailPage";

export default function App() {
  const [competitions, setCompetitions] = useState([]);
  const [selectedCompetition, setSelectedCompetition] = useState(null);
  const [matchesPayload, setMatchesPayload] = useState(null);
  const [selectedMatch, setSelectedMatch] = useState(null);
  const [sidebarLoading, setSidebarLoading] = useState(true);
  const [matchesLoading, setMatchesLoading] = useState(false);
  const [detailsLoading, setDetailsLoading] = useState(false);
  const [error, setError] = useState("");
  const [route, setRoute] = useState(getCurrentRoute());

  useEffect(() => {
    loadCompetitions();
  }, []);

  useEffect(() => {
    function handlePopState() {
      setRoute(getCurrentRoute());
    }

    window.addEventListener("popstate", handlePopState);
    return () => window.removeEventListener("popstate", handlePopState);
  }, []);

  useEffect(() => {
    if (route.type === "match" && route.matchId > 0) {
      loadMatchByID(route.matchId);
    }
  }, [route.type, route.matchId]);

  async function loadCompetitions() {
    setSidebarLoading(true);
    setError("");

    try {
      const response = await fetch("/competitions");
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Erro ao carregar campeonatos");
      }

      const leagueCompetitions = (data.competitions || []).filter(
        (competition) => competition.type === "LEAGUE"
      );

      setCompetitions(leagueCompetitions);

      if (leagueCompetitions.length > 0) {
        await handleCompetitionSelect(leagueCompetitions[0]);
      }
    } catch (requestError) {
      setError(requestError.message || "Erro ao carregar campeonatos");
    } finally {
      setSidebarLoading(false);
    }
  }

  async function handleCompetitionSelect(competition) {
    setSelectedCompetition(competition);
    setSelectedMatch(null);
    setMatchesPayload(null);
    setMatchesLoading(true);
    setError("");

    try {
      const response = await fetch(`/competitions/${competition.code}/matches/current`);
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Erro ao carregar jogos da rodada");
      }

      setMatchesPayload(data);
    } catch (requestError) {
      setError(requestError.message || "Erro ao carregar jogos da rodada");
    } finally {
      setMatchesLoading(false);
    }
  }

  async function handleMatchSelect(match) {
    await loadMatchByID(match.id);
  }

  async function loadMatchByID(matchID) {
    setDetailsLoading(true);
    setError("");

    try {
      const response = await fetch(`/matches/${matchID}`);
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Erro ao carregar detalhes da partida");
      }

      setSelectedMatch(data);
    } catch (requestError) {
      setError(requestError.message || "Erro ao carregar detalhes da partida");
    } finally {
      setDetailsLoading(false);
    }
  }

  function openMatchDetailPage(match) {
    setSelectedMatch(match);
    window.history.pushState({}, "", `/matches/${match.id}`);
    setRoute({ type: "match", matchId: match.id });
  }

  function goBackToOverview() {
    window.history.pushState({}, "", "/");
    setRoute({ type: "overview", matchId: null });
  }

  if (route.type === "match" && selectedMatch) {
    return <MatchDetailPage match={selectedMatch} onBack={goBackToOverview} />;
  }

  if (route.type === "match") {
    return (
      <main className="detail-page">
        <header className="detail-page-header">
          <button type="button" className="back-button" onClick={goBackToOverview}>
            Voltar
          </button>
          <div>
            <p className="eyebrow">Match Centre</p>
            <h1>Carregando partida</h1>
            <p className="subtitle">Buscando detalhes completos do jogo selecionado.</p>
          </div>
        </header>
        {error ? <div className="error-box">{error}</div> : <div className="loading-box">Carregando detalhes da partida...</div>}
      </main>
    );
  }

  return (
    <main className="layout">
      <CompetitionSidebar
        competitions={competitions}
        loading={sidebarLoading}
        selectedCompetitionCode={selectedCompetition?.code}
        onSelect={handleCompetitionSelect}
      />

      <section className="content">
        <header className="page-hero">
          <p className="eyebrow">Match Centre</p>
          <h1>Rodada atual dos campeonatos</h1>
          <p className="subtitle">
            Escolha um campeonato à esquerda para ver os jogos da rodada atual e abrir os detalhes da partida.
          </p>
        </header>

        {error ? <div className="error-box">{error}</div> : null}

        <div className="content-grid">
          <MatchList
            competition={selectedCompetition}
            payload={matchesPayload}
            loading={matchesLoading}
            onSelectMatch={handleMatchSelect}
            selectedMatchId={selectedMatch?.id}
          />

          <MatchDetails
            match={selectedMatch}
            loading={detailsLoading}
            onOpenDetails={openMatchDetailPage}
          />
          
        </div>
      </section>
    </main>
  );
}

function getCurrentRoute() {
  const match = window.location.pathname.match(/^\/matches\/(\d+)$/);

  if (match) {
    return {
      type: "match",
      matchId: Number(match[1]),
    };
  }

  return {
    type: "overview",
    matchId: null,
  };
}
