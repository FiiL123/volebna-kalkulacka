import { useEffect, useState } from 'react';
import { fetchResults } from './api';
import type { PublicResults, QuestionResult, SeatResult } from './api';
import { Contribution } from './Contribution';
import { formatPercent } from './score';
import { SeatChart } from './SeatChart';

export function Results() {
  const [data, setData] = useState<PublicResults>();
  const [error, setError] = useState(false);

  async function load() {
    setError(false);
    try { setData(await fetchResults()); }
    catch { setError(true); }
  }

  useEffect(() => { void load(); }, []);

  return <div className="shell content result-view">
    <header className="results-heading">
      <p className="eyebrow">Parlamentné voľby 2023</p>
      <h1>Výsledky pilotu</h1>
      <p className="intro">Pozrite si, ako vyberali návštevníci a ako by sa ich odpovede premietli do 150 kresiel.</p>
    </header>
    {error && <div role="alert" className="card"><p>Výsledky sa nepodarilo načítať.</p><button className="secondary" onClick={load}>Skúsiť znova</button></div>}
    {!data && !error && <p role="status">Načítavame výsledky…</p>}
    {data && <>
      <dl className="metrics">
        <div><dt>Odoslané dotazníky</dt><dd>{data.results.submissions}</dd></div>
        <div><dt>Hlasy pre simuláciu</dt><dd>{data.results.contributing}</dd></div>
      </dl>
      <SeatComparison seats={data.results.seats} seatSource={data.seatSource} />
      <QuestionResults questions={data.results.questions} minimum={data.results.minimum} total={data.results.submissions} names={data.names} />
      <Methodology data={data} />
    </>}
    <Contribution onWithdrawal={load} />
  </div>;
}

function SeatComparison({ seats, seatSource }: { seats: SeatResult[]; seatSource: string }) {
  const visible = seats.some(row => row.simulated !== undefined);
  const ranked = [...seats].sort((a, b) => b.official - a.official || (b.simulated ?? 0) - (a.simulated ?? 0));
  const leading = ranked.filter(row => row.official > 0 || (row.simulated ?? 0) > 0);
  const rest = ranked.filter(row => row.official === 0 && !row.simulated);
  const chartScale = Math.max(1, ...leading.map(row => Math.max(row.official, row.simulated ?? 0)));
  const row = (seat: SeatResult) => <tr key={seat.id}>
    <th scope="row">{seat.name}</th>
    <td>
      <span>{seat.official}</span>
      <div className="seat-track" aria-hidden="true"><div style={{ width: (100 * seat.official / chartScale) + '%' }} /></div>
    </td>
    <td>
      <span>{seat.simulated ?? '—'}</span>
      <div className="seat-track simulated" aria-hidden="true"><div style={{ width: (100 * (seat.simulated ?? 0) / chartScale) + '%' }} /></div>
    </td>
  </tr>;

  return <section aria-labelledby="seats-title">
    <h2 id="seats-title">Porovnanie mandátov</h2>
    <p>Simulácia vychádza z odpovedí návštevníkov pilotu. Do pilotu sa zapájajú dobrovoľní návštevníci. Výsledok závisí aj od výberu pätnástich tém a ponúknutých návrhov.</p>
    <div className="seat-charts">
      <SeatChart title="Voľby 2023" seats={leading} result="official" />
      {visible && <SeatChart title="Simulácia pilotu" seats={leading} result="simulated" />}
    </div>
    {!visible && <p role="status" className="notice">Simulácia sa zobrazí po prvom hlase s aspoň jedným vybraným návrhom.</p>}
    <div className="card table-card">
      <table>
        <thead><tr><th scope="col">Strana alebo koalícia</th><th scope="col">Voľby 2023</th><th scope="col">Simulácia pilotu</th></tr></thead>
        <tbody>{leading.map(row)}</tbody>
        <tfoot><tr><th scope="row">Spolu</th><td>150</td><td>{visible ? seats.reduce((sum, item) => sum + (item.simulated ?? 0), 0) : '—'}</td></tr></tfoot>
      </table>
      <details className="other-lists">
        <summary>Ďalšie kandidátky bez mandátu ({rest.length})</summary>
        <table>
          <thead><tr><th scope="col">Strana alebo koalícia</th><th scope="col">Voľby 2023</th><th scope="col">Simulácia pilotu</th></tr></thead>
          <tbody>{rest.map(row)}</tbody>
        </table>
      </details>
    </div>
    <p className="small"><a href={seatSource} target="_blank" rel="noreferrer">Štatistický úrad SR · oficiálne mandáty 2023</a></p>
  </section>;
}

function QuestionResults({ questions, total, minimum, names }: {
  questions?: QuestionResult[]; total: number; minimum: number; names: Record<string, string>;
}) {
  return <section aria-labelledby="questions-title">
    <h2 id="questions-title">Ako hlasovali návštevníci</h2>
    {!questions ? <p className="notice">Odpovede podľa tém sa zobrazia po {minimum} odoslaných dotazníkoch.</p> :
      <div className="accordions">
        {questions.map(question => <details key={question.id}>
          <summary>{question.topic} <span>{question.title}</span></summary>
          <div className="details-body">
            <p className="small">Počet odpovedí v tejto otázke · {total}</p>
            <ul className="bars">
              {question.choices.map(choice => <li key={choice.id}>
                <div className="bar-label">
                  <div>
                    <span>{choice.text}</span>
                    {!!choice.authors?.length && <div className="small bar-authors">
                      {choice.authors.map(id => names[id]).join(' · ')}
                    </div>}
                  </div>
                  <span>{choice.count} · {formatPercent(choice.share)}</span>
                </div>
                <div className="bar-track" aria-hidden="true"><div style={{ width: (100 * choice.share) + '%' }} /></div>
              </li>)}
            </ul>
          </div>
        </details>)}
      </div>}
  </section>;
}

function Methodology({ data }: { data: PublicResults }) {
  return <section aria-labelledby="method-title">
    <h2 id="method-title">Metodika a zdroje</h2>
    <div className="accordions">
      <details>
        <summary>Výber otázok a volebných programov</summary>
        <div className="details-body">
          <p>Vychádzali sme z desiatich kandidátok s najväčším počtom hlasov v roku 2023. Do pilotu sme vybrali pätnásť tém s doloženými návrhmi aspoň troch kandidátok a s aspoň tromi odlišnými možnosťami. Každá kandidátka je zastúpená v 8 až 10 otázkach. Pri návrhoch uvádzame volebný program alebo iný dobový verejný zdroj. Takmer zhodné návrhy sme zlúčili. Zoznam nižšie uvádza zdroje v poradí podľa počtu hlasov.</p>
          <ol className="manifestos">{data.manifestos.map(manifesto => <li key={manifesto.list}>
            {manifesto.url ? <a href={manifesto.url} target="_blank" rel="noreferrer">{data.names[manifesto.list]}</a> :
              <>{data.names[manifesto.list]} · {manifesto.omission}</>}
          </li>)}</ol>
          <p>Pri Republike používame dobovú kópiu kapitoly o doprave, ktorú v septembri 2023 zverejnila Cyklokoalícia.</p>
          <p><a href={data.voteSource} target="_blank" rel="noreferrer">Štatistický úrad SR · oficiálne hlasy 2023</a></p>
        </div>
      </details>
      <details>
        <summary>Ako vznikne hlas a prepočet na kreslá</summary>
        <div className="details-body">
          <p>Každý dotazník s aspoň jedným vybraným návrhom rozdeľuje jeden hlas rovnomerne medzi vybrané návrhy. Pri spoločnom návrhu sa jeho podiel rovnomerne rozdelí medzi autorov. Voľba „Žiadny z návrhov“ sa započíta v danej otázke. Ak ju účastník zvolí pri všetkých otázkach, do simulácie nepridá hlas.</p>
          <p>Simulácia uplatňuje hranice 5 % pre strany, 7 % pre koalície dvoch alebo troch strán a 10 % pre väčšie koalície. Ak nepostúpi nikto, hranice sa postupne znížia podľa § 67.</p>
          <p>Na výpočet používame presný podiel hlasov postupujúcich kandidátok a čísla 151. Kreslá sa dorovnajú podľa zvyškov pri delení a pri zhode podľa počtu hlasov. Pri úplnej zhode rozhodne poradové číslo kandidátky z roku 2023. Pri prideľovaní má prednosť nižšie číslo.</p>
          <p><a href={data.lawSource} target="_blank" rel="noreferrer">Volebný zákon účinný v roku 2023 · § 66 až § 68</a></p>
        </div>
      </details>
    </div>
  </section>;
}
