import { useEffect, useRef, useState } from 'react';
import { fetchQuestions, fetchReveal } from './api';
import type { Option, QuestionSet, Reveal } from './api';
import { Contribution } from './Contribution';
import { formatPercent, scoreAnswers, VOTE_UNITS } from './score';

function shuffle(options: Option[]) {
  const proposals = options.filter(option => option.id !== 'none');
  for (let i = proposals.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [proposals[i], proposals[j]] = [proposals[j]!, proposals[i]!];
  }
  return [...proposals, ...options.filter(option => option.id === 'none')];
}

export function Questionnaire() {
  const [data, setData] = useState<QuestionSet>();
  const [answers, setAnswers] = useState<string[]>([]);
  const [reveal, setReveal] = useState<Reveal>();
  const [step, setStep] = useState(-1);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const heading = useRef<HTMLHeadingElement>(null);

  function load() {
    setError('');
    fetchQuestions().then(payload => {
      setData({
        ...payload,
        questions: payload.questions.map(question => ({ ...question, options: shuffle(question.options) })),
      });
      setAnswers(payload.questions.map(() => ''));
    }).catch(() => setError('Dotazník sa nepodarilo načítať.'));
  }

  useEffect(load, []);
  useEffect(() => {
    if (step < 0 && !reveal) return;
    heading.current?.focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }, [step, reveal]);

  async function advance() {
    if (!data || !answers[step]) return;
    if (step + 1 < data.questions.length) {
      setStep(step + 1);
      return;
    }
    setBusy(true);
    setError('');
    try {
      const result = await fetchReveal();
      if (result.version !== data.version) {
        setError('Dotazník sa medzitým zmenil. Obnovte stránku a vyplňte aktuálnu verziu.');
        return;
      }
      scoreAnswers(result.questions, answers);
      setReveal(result);
    } catch {
      setError('Výsledok sa nepodarilo načítať. Vaše odpovede sú stále v prehliadači.');
    } finally {
      setBusy(false);
    }
  }

  if (reveal && data) return <div className="shell content result-view">
    <PersonalResult reveal={reveal} answers={answers} heading={heading} />
    <Contribution completion={{ version: data.version, answers }} />
    <SourceReview reveal={reveal} answers={answers} />
    <div className="actions">
      <a className="button primary" href="/vysledky">Pozrieť verejné výsledky</a>
      <a className="button secondary" href="/">Začať odznova</a>
    </div>
  </div>;

  const question = data?.questions[step];
  if (!question || !data) return <div className="shell content">
    <section className="hero">
      <div className="hero-copy">
        <p className="eyebrow">Slovensko · Parlamentné voľby 2023</p>
        <h1>Čo ak volíme<br /> <mark>návrhy?</mark></h1>
        <p>Vyberte si z návrhov z roku 2023 v pätnástich témach. Autorov uvidíte až na konci, spolu s tým, ako sa medzi strany rozdelil váš hlas.</p>
        <button type="button" className="primary" disabled={!data && !error} onClick={() => data ? setStep(0) : load()}>
          {error ? 'Skúsiť znova' : 'Začať dotazník'}
        </button>
        {error && <p role="alert">{error}</p>}
      </div>
      <div className="hero-art" aria-hidden="true">
        <div className="ballot ballot-back" />
        <div className="ballot ballot-front"><i /><i /><i /><i className="checked" /><i /><i /></div>
      </div>
    </section>
    <div className="home-note">
      <p>Verejné výsledky ukážu, ako sa odpovede návštevníkov premietnu do 150 kresiel v porovnaní s voľbami 2023.</p>
      <a href="/vysledky">Porovnať mandáty</a>
    </div>
  </div>;

  return <div className="shell content quiz">
    <div className="quiz-meta">
      <p className="eyebrow">{question.topic}</p>
      <span>Otázka {step + 1} z {data.questions.length}</span>
    </div>
    <progress max={data.questions.length} value={step + 1} aria-label="Poradie otázky" />
    <form onSubmit={event => { event.preventDefault(); void advance(); }}>
      <h1 tabIndex={-1} ref={heading} id="question-title">{question.title}</h1>
      <fieldset aria-labelledby="question-title">
        <legend className="sr-only">Vyberte jednu možnosť</legend>
        {question.options.map(option => <label key={option.id} className={'choice' + (option.id === 'none' ? ' none' : '')}>
          <input type="radio" name={question.id} value={option.id} checked={answers[step] === option.id} disabled={busy}
            onChange={() => {
              setError('');
              setAnswers(prior => prior.map((answer, i) => i === step ? option.id : answer));
            }} />
          <span>{option.text}</span>
        </label>)}
      </fieldset>
      {error && <p role="alert">{error}</p>}
      <div className="actions quiz-actions">
        <button type="button" className="secondary" disabled={busy} onClick={() => setStep(step - 1)}>Späť</button>
        <button className="primary" disabled={!answers[step] || busy}>
          {busy ? 'Načítavame…' : step + 1 === data.questions.length ? 'Zobraziť môj výsledok' : 'Ďalšia otázka'}
        </button>
      </div>
    </form>
  </div>;
}

function PersonalResult({ reveal, answers, heading }: {
  reveal: Reveal;
  answers: string[];
  heading: React.Ref<HTMLHeadingElement>;
}) {
  const shares = Object.entries(scoreAnswers(reveal.questions, answers))
    .sort(([idA, a], [idB, b]) => b - a || (reveal.names[idA] ?? idA).localeCompare(reveal.names[idB] ?? idB, 'sk'));
  return <section className="personal">
    <p className="eyebrow">Osobný výsledok · Parlamentné voľby 2023</p>
    <h1 ref={heading} tabIndex={-1}>Ako sa rozdelil váš hlas</h1>
    <p className="intro">Každý vybraný návrh má rovnakú váhu. Spoločný návrh rozdeľuje svoj podiel rovnomerne medzi autorov.</p>
    <div className="card">
      {shares.length === 0 ? <p>Pri všetkých otázkach ste zvolili „Žiadny z návrhov“. Váš hlas nepripadol žiadnej strane ani koalícii.</p> :
        <ul className="bars">
          {shares.map(([id, units]) => <li key={id}>
            <div className="bar-label"><strong>{reveal.names[id]}</strong><span>{formatPercent(units / VOTE_UNITS)}</span></div>
            <div className="bar-track" aria-hidden="true"><div style={{ width: (100 * units / VOTE_UNITS) + '%' }} /></div>
          </li>)}
        </ul>}
    </div>
  </section>;
}

function SourceReview({ reveal, answers }: { reveal: Reveal; answers: string[] }) {
  return <section aria-labelledby="sources-title">
    <h2 id="sources-title">Kto navrhol jednotlivé riešenia</h2>
    <div className="accordions">
      {reveal.questions.map((question, i) => <details key={question.id}>
        <summary>{question.topic} <span>{question.title}</span></summary>
        <div className="details-body">
          {answers[i] === 'none' && <p><strong>Vaša voľba</strong> · Žiadny z návrhov</p>}
          {question.options.map(option => <article key={option.id}>
            {answers[i] === option.id && <p className="eyebrow">Vaša voľba</p>}
            <h3>{option.text}</h3>
            {option.sources.map(source => <div key={source.list} className="citation">
              <strong>{reveal.names[source.list]}</strong>
              <blockquote>„{source.excerpt}“</blockquote>
              <a href={source.url} target="_blank" rel="noreferrer">Program · {source.location}</a>
            </div>)}
          </article>)}
        </div>
      </details>)}
    </div>
  </section>;
}
