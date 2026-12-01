import { useEffect, useState } from 'react';
import { ApiError, submitAnswers, withdrawContribution } from './api';
import { getOrCreateReceipt, readReceipt, setReceiptState } from './receipt';

export function Contribution({ completion, onWithdrawal }: {
  completion?: { version: string; answers: string[] };
  onWithdrawal?: () => void;
}) {
  const [state, setState] = useState<'loading' | 'empty' | 'pending' | 'active' | 'withdrawn' | 'unavailable'>('loading');
  const [consent, setConsent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');

  useEffect(() => {
    let mounted = true;
    function refresh() {
      readReceipt().then(receipt => {
        if (mounted) setState(receipt?.state ?? 'empty');
      }).catch(() => { if (mounted) setState('unavailable'); });
    }
    refresh();
    window.addEventListener('focus', refresh);
    return () => {
      mounted = false;
      window.removeEventListener('focus', refresh);
    };
  }, []);

  async function send() {
    if (!completion || !consent) return;
    setBusy(true);
    setMessage('');
    try {
      const receipt = await getOrCreateReceipt();
      if (receipt.state !== 'pending') {
        setState(receipt.state);
        return;
      }
      let next: 'active' | 'withdrawn' = 'active';
      try {
        await submitAnswers(completion.version, completion.answers, receipt.token);
      } catch (error) {
        if (error instanceof ApiError && error.code === 'withdrawn') next = 'withdrawn';
        else if (!(error instanceof ApiError && error.code === 'duplicate')) throw error;
      }
      setState(next);
      const saved = await setReceiptState(receipt, next).catch(() => {
        setMessage('Stav príspevku sa nepodarilo uložiť v prehliadači.');
      });
      if (saved) setState(saved.state);
    } catch {
      setState('pending');
      setMessage('Odoslanie sa nepodarilo potvrdiť. Môžete ho skúsiť znova alebo odvolať súhlas.');
    } finally {
      setBusy(false);
    }
  }

  async function withdraw() {
    setBusy(true);
    setMessage('');
    try {
      const receipt = await readReceipt();
      if (!receipt) throw new Error('Receipt unavailable');
      await withdrawContribution(receipt.token);
      setState('withdrawn');
      onWithdrawal?.();
      await setReceiptState(receipt, 'withdrawn').catch(() => {
        setMessage('Odpovede boli odstránené. Stav sa nepodarilo uložiť v prehliadači.');
      });
    } catch {
      setMessage('Odvolanie sa nepodarilo potvrdiť. Skúste znova.');
    } finally {
      setBusy(false);
    }
  }

  if (!completion && !['pending', 'active', 'withdrawn'].includes(state)) return null;

  return <section className="card contribution" aria-labelledby="contribution-title">
    <h2 id="contribution-title">Váš príspevok do pilotu</h2>
    {state === 'loading' && <p role="status">Načítavame stav príspevku…</p>}
    {state === 'unavailable' && <p>Prehliadač neumožňuje uložiť kód potrebný na odoslanie a odvolanie súhlasu.</p>}
    {state === 'withdrawn' && <p role="status">Súhlas bol odvolaný. Vaše odpovede sú odstránené z verejných súhrnov.</p>}
    {state === 'active' && <p role="status">Z tohto prehliadača ste už odoslali odpovede do pilotu.</p>}
    {completion && (state === 'empty' || state === 'pending') && <>
      <p>Ak sa rozhodnete prispieť, odošlete {completion.answers.length} odpovedí, verziu dotazníka a náhodný kód. Odpovede použijeme na výpočet verejných súhrnov a simulácie mandátov.</p>
      <p>Súhlas môžete odvolať tu alebo na stránke výsledkov v tom istom profile prehliadača. Po vymazaní údajov webu môžete stratiť prístup ku kódu na odvolanie. Po odvolaní ostane v databáze iba odtlačok kódu, aby sa odpovede nezapočítali znova.</p>
      <label className="consent"><input type="checkbox" checked={consent} onChange={event => setConsent(event.target.checked)} />
        Výslovne súhlasím so spracovaním mojich odpovedí na výpočet verejných výsledkov pilotu.
      </label>
      <div className="actions">
        <button className="primary" type="button" disabled={!consent || busy} onClick={send}>Započítať odpovede</button>

      </div>
    </>}
    {state === 'pending' && !completion && <p>V tomto prehliadači sa začalo odosielanie odpovedí. Súhlas môžete odvolať aj bez potvrdenia odoslania.</p>}
    {(state === 'active' || state === 'pending') && <button className="quiet" type="button" disabled={busy} onClick={withdraw}>Odvolať súhlas a odstrániť odpovede</button>}
    {message && <p role="alert">{message}</p>}
  </section>;
}
