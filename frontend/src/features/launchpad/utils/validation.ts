export const isHex = (s: string) => /^0x[0-9a-fA-F]*$/.test(s);
export const isAddress = (s: string) => /^0x[0-9a-fA-F]{40}$/.test(s);

export function validTimeWindow(start?: string, end?: string) {
  if (!start || !end) return true;
  return new Date(start).getTime() < new Date(end).getTime();
}

export function inRange01(v?: string) {
  if (v === undefined || v === '') return true;
  const n = Number(v);
  return !Number.isNaN(n) && n >= 0 && n <= 1;
}

export function positive(v?: string) {
  if (v === undefined || v === '') return true;
  const n = Number(v);
  return !Number.isNaN(n) && n > 0;
}


