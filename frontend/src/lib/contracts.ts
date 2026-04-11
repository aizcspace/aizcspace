export const PLATFORM_SYMBOL: string = (import.meta as any).env?.VITE_PLATFORM_TOKEN_SYMBOL || 'AIZC';
export const PTKN_ADDRESS: `0x${string}` | '' = (import.meta as any).env?.VITE_PTKN_ADDR || (import.meta as any).env?.VITE_PLATFORM_TOKEN_ADDRESS || '';
export const STAKEVAULT_ADDRESS: `0x${string}` | '' = (import.meta as any).env?.VITE_STAKEVAULT_ADDR || '';

// 将 ABI 作为 JSON 字符串写入 .env，并在此解析；留空时代表占位
function parseAbi(envKey: string): any[] | undefined {
  const raw = (import.meta as any).env?.[envKey];
  if (!raw) return undefined;
  try {
    const obj = JSON.parse(raw as string);
    return Array.isArray(obj) ? obj : undefined;
  } catch {
    return undefined;
  }
}

export const ERC20_ABI: any[] | undefined = parseAbi('VITE_ERC20_ABI');
export const STAKEVAULT_ABI: any[] | undefined = parseAbi('VITE_STAKEVAULT_ABI');


