// Mock API for OpenHands admin workflows management

export type Template = { id: string; name: string; category: string; nodes: number; owner: string; tags: string; updated: string; status: string };
export type Version = { id: string; template: string; version: string; changelog: string; built: string; status: string };
export type Release = { id: string; template: string; version: string; target: string; editable: boolean; rollout: string; status: string; created: string };
export type Run = { id: string; workflow: string; project: string; runs: number; success: string; p95: string; failed: number; last: string; status?: string };

let TEMPLATES: Template[] = [
  { id:'T-001', name:'ETL Pipeline', category:'ETL', nodes:8, owner:'ops', tags:'etl,nightly', updated:'2025-09-01', status:'ready' },
  { id:'T-002', name:'RAG Knowledge', category:'RAG', nodes:10, owner:'r2r', tags:'rag,qa', updated:'2025-08-28', status:'ready' },
];

let VERSIONS: Version[] = [
  { id:'V-1001', template:'ETL Pipeline', version:'v2', changelog:'优化节点与重试', built:'2025-09-01', status:'released' },
];

let RELEASES: Release[] = [
  { id:'R-5001', template:'ETL Pipeline', version:'v2', target:'project:P-101', editable:false, rollout:'now', status:'released', created:'09:30' },
];

let RUNS: Run[] = [
  { id:'W-2001', workflow:'etl-v2', project:'P-101', runs:120, success:'99.2%', p95:'1.3s', failed:2, last:'09:58', status:'idle' },
];

export async function listTemplates(): Promise<Template[]> { return delayClone(TEMPLATES); }
export async function listVersions(): Promise<Version[]> { return delayClone(VERSIONS); }
export async function listReleases(): Promise<Release[]> { return delayClone(RELEASES); }
export async function listRuns(): Promise<Run[]> { return delayClone(RUNS); }

export async function releaseWorkflow(payload: { template: string; version: string; target: string; namespace?: string; vars?: string }) {
  const id = 'R-' + Math.floor(Math.random()*9000+1000);
  RELEASES = [{ id, template:payload.template, version:payload.version, target:payload.target, editable:false, rollout:'now', status:'released', created:new Date().toTimeString().slice(0,5) }, ...RELEASES];
  return delayClone({ ok:true, id });
}

export async function startRun(payload: { workflow: string; project: string }) {
  const id = 'RUN-' + Math.floor(Math.random()*9000+1000);
  RUNS = [{ id, workflow:payload.workflow, project:payload.project, runs:1, success:'--', p95:'--', failed:0, last:new Date().toTimeString().slice(0,5), status:'running' }, ...RUNS];
  return delayClone({ ok:true, id });
}

export async function cancelRun(id: string) {
  RUNS = RUNS.map(r => r.id===id ? { ...r, status:'cancelled' } : r);
  return delayClone({ ok:true });
}

export async function getRunLogs(id: string): Promise<string[]> {
  return delayClone([
    `[${new Date().toISOString()}] starting run ${id}...`,
    `[${new Date().toISOString()}] fetching inputs`,
    `[${new Date().toISOString()}] executing nodes ...`,
    `[${new Date().toISOString()}] finished with status=success`,
  ]);
}

function delayClone<T>(data: T, ms = 200): Promise<T> {
  return new Promise(resolve => setTimeout(()=> resolve(structuredClone(data)), ms));
}


