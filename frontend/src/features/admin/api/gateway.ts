// 轻量占位 API 客户端。后续可替换为真实后端接口。

export type VmSpec = { name: string; image: string; cpu: number|string; mem: number|string; disk: number|string; net: string };
export type K8sSpec = { ns: string; deploy: string; replicas: number|string; svc: string; ing: string };

export async function approveApplication(id: string): Promise<{ taskId: string }>{
  await delay(300);
  return { taskId: `task-${id}` };
}

export async function createHarvesterVM(spec: VmSpec): Promise<{ vmName: string; taskId: string }>{
  await delay(500);
  return { vmName: spec.name, taskId: `vm-${spec.name}` };
}

export async function createK8sResources(spec: K8sSpec): Promise<{ ns: string; taskId: string }>{
  await delay(500);
  return { ns: spec.ns, taskId: `k8s-${spec.ns}` };
}

export async function pollTask(_taskId: string): Promise<'running'|'succeeded'|'failed'>{
  await delay(600);
  // 简单随机结果（演示）
  const ok = Math.random() > 0.05;
  return ok ? 'succeeded' : 'failed';
}

function delay(ms: number){ return new Promise(res=>setTimeout(res, ms)); }


