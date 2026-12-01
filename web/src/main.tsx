import { createRoot } from 'react-dom/client';
import { Questionnaire } from './Questionnaire';
import { Results } from './Results';
import './styles.css';

function App() {
  const results = location.pathname === '/vysledky';
  return <>
    <a className="skip" href="#hlavny-obsah">Preskočiť na obsah</a>
    <header className="site-header">
      <div className="shell header-layout">
        <a className="brand" href="/"><span className="mark" aria-hidden="true" />Voľba návrhov</a>
        <nav aria-label="Hlavná navigácia">
          <a href="/" aria-current={results ? undefined : 'page'}>Dotazník</a>
          <a href="/vysledky" aria-current={results ? 'page' : undefined}>Výsledky</a>
        </nav>
      </div>
    </header>
    <main id="hlavny-obsah" tabIndex={-1}>{results ? <Results /> : <Questionnaire />}</main>
    <footer className="site-footer"><div className="shell">Voľba návrhov · pilot pre voľby 2023</div></footer>
  </>;
}

createRoot(document.getElementById('root')!).render(<App />);
