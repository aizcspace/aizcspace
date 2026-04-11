export type LaunchpadProject = { id:string; name:string; owner:string; stage:string; goal:string; raised:string; start:string; end:string; status:string };
export type LaunchpadOrder = { id:string; project:string; wallet:string; amount:string; status:string; created:string };

async function http<T>(url:string, init?:RequestInit, fallback?:T):Promise<T>{
  try {
    const res = await fetch(url, { headers:{ 'Content-Type':'application/json' }, credentials:'include', ...init });
    if (!res.ok) throw new Error(`${res.status}`);
    return await res.json();
  } catch (e){
    if (fallback) return fallback;
    throw e;
  }
}

export function listProjects(q:string, page:number){
  const url = `/admin/launchpad/projects?q=${encodeURIComponent(q||'')}&page=${page||1}`;
  const fallback = { items:[
    { id:'LP-001', name:'AI客服系统', owner:'Acme', stage:'review', goal:'10,000 AIZ', raised:'3,200 AIZ', start:'09-05', end:'09-20', status:'pending' },
    { id:'LP-002', name:'RAG 知识平台', owner:'CryptoDAO', stage:'live', goal:'20,000 AIZ', raised:'12,480 AIZ', start:'09-01', end:'09-30', status:'live' },
  ], total:2 };
  return http(url, undefined, fallback);
}

export function listOrders(q:string, page:number){
  const url = `/admin/launchpad/orders?q=${encodeURIComponent(q||'')}&page=${page||1}`;
  const fallback = { items:[
    { id:'O-1001', project:'LP-002', wallet:'0xabc...12', amount:'320 AIZ', status:'paid', created:'09:21' },
    { id:'O-1002', project:'LP-002', wallet:'0xdef...89', amount:'120 AIZ', status:'paid', created:'09:18' },
  ], total:2 };
  return http(url, undefined, fallback);
}

export function approveProject(projectId:string, body?:any){
  return http(`/admin/launchpad/reviews/${projectId}/approve`, { method:'POST', body: JSON.stringify(body||{}) }, { ok:true } as any);
}
export function rejectProject(projectId:string, body?:any){
  return http(`/admin/launchpad/reviews/${projectId}/reject`, { method:'POST', body: JSON.stringify(body||{}) }, { ok:true } as any);
}

export function launchProject(projectId:string, payload:any){
  return http(`/admin/launchpad/projects/${projectId}/launch`, { method:'POST', body: JSON.stringify(payload) }, { ok:true } as any);
}


