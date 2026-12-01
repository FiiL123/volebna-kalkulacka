type Receipt = { token: string; state: 'pending' | 'active' | 'withdrawn' };

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open('volba-navrhov', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('pilot');
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

async function updateReceipt(update?: (prior: Receipt | undefined) => Receipt): Promise<Receipt | undefined> {
  const db = await openDatabase();
  try {
    return await new Promise((resolve, reject) => {
      const transaction = db.transaction('pilot', update ? 'readwrite' : 'readonly');
      const store = transaction.objectStore('pilot');
      const request = store.get('receipt');
      let saved: Receipt | undefined;
      request.onsuccess = () => {
        saved = request.result;
        if (update) {
          try {
            saved = update(saved);
            store.put(saved, 'receipt');
          } catch (error) {
            transaction.abort();
            reject(error);
          }
        }
      };
      transaction.oncomplete = () => resolve(saved);
      transaction.onabort = () => reject(transaction.error);
    });
  } finally {
    db.close();
  }
}

export const readReceipt = () => updateReceipt();

export async function getOrCreateReceipt(): Promise<Receipt> {
  const saved = await updateReceipt(prior => {
    if (prior) return prior;
    const random = crypto.getRandomValues(new Uint8Array(32));
    const token = btoa(String.fromCharCode(...random)).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '');
    return { token, state: 'pending' };
  });
  if (!saved) throw new Error('Receipt unavailable');
  return saved;
}

export function setReceiptState(receipt: Receipt, state: Receipt['state']) {
  return updateReceipt(prior => prior?.state === 'withdrawn' ? prior : { token: receipt.token, state });
}
