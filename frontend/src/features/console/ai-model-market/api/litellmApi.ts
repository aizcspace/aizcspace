// LiteLLM Models API
import { API_CONFIG } from '../../../../services/api-simple';

export interface LiteLLMModel {
  id: string;
  object: string;
  created: number;
  owned_by: string;
}

export interface LiteLLMModelsResponse {
  data: LiteLLMModel[];
  object: string;
}

/**
 * 获取LiteLLM所有可用模型列表
 * 通过Gateway代理访问LiteLLM API
 */
export async function fetchLiteLLMModels(): Promise<LiteLLMModel[]> {
  try {
    const base = API_CONFIG.BASE_URL;
    const url = `${base}/v2/litellm/models`;

    const response = await fetch(url, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('[LiteLLM] Failed to fetch models:', response.statusText);
      return [];
    }

    const data: LiteLLMModelsResponse = await response.json();
    return data.data || [];
  } catch (error) {
    console.error('[LiteLLM] Error fetching models:', error);
    return [];
  }
}

/**
 * 将LiteLLM模型ID映射到用户友好的名称
 */
export function getLiteLLMModelDisplayName(modelId: string): string {
  // 移除版本号和日期后缀，提取核心名称
  const coreNameMatch = modelId.match(/^([a-z0-9-]+?)(?:-\d+|-v?\d+\.\d+|-\d{6}|-thinking|-vision|-flash|-pro|-mini|-max|-turbo|-preview)?/i);
  if (coreNameMatch) {
    const coreName = coreNameMatch[1];
    // 首字母大写
    return coreName.split('-').map(word =>
      word.charAt(0).toUpperCase() + word.slice(1)
    ).join(' ');
  }
  return modelId;
}

/**
 * 从LiteLLM模型ID推断提供商
 */
export function getLiteLLMModelProvider(modelId: string, ownedBy: string): string {
  const lowerID = modelId.toLowerCase();

  // OpenAI models (including GPT, O1, and CODEX variants)
  if (lowerID.startsWith('gpt-') || lowerID.startsWith('o1-') || lowerID.includes('-codex')) return 'OpenAI';
  if (lowerID.startsWith('claude-')) return 'Anthropic';
  if (lowerID.startsWith('gemini-')) return 'Google';
  if (lowerID.startsWith('deepseek-')) return 'DeepSeek';
  if (lowerID.startsWith('doubao-')) return 'Bytedance';
  if (lowerID.startsWith('glm-')) return 'Zhipu AI';
  if (lowerID.startsWith('kimi-')) return 'Moonshot AI';
  if (lowerID.startsWith('grok-')) return 'xAI';
  if (lowerID.startsWith('jimeng-')) return 'JD AI';
  if (lowerID.startsWith('ling-')) return 'Ling AI';
  if (lowerID.startsWith('qwen-')) return 'Alibaba';
  if (lowerID.startsWith('yi-')) return '01.AI';
  if (lowerID.startsWith('baichuan-')) return 'Baichuan';
  if (lowerID.startsWith('chatglm-')) return 'Zhipu AI';

  // 如果owned_by不是openai（LiteLLM默认值），使用它
  if (ownedBy && ownedBy !== 'openai') {
    return ownedBy.charAt(0).toUpperCase() + ownedBy.slice(1);
  }

  return 'Unknown';
}

/**
 * 从LiteLLM模型ID推断分类
 */
export function getLiteLLMModelCategory(modelId: string): 'llm' | 'embedding' | 'image-gen' | 'image-understanding' | 'speech' | 'audio' | 'video' {
  const lowerID = modelId.toLowerCase();

  if (lowerID.includes('embedding') || lowerID.includes('embed')) return 'embedding';
  if (lowerID.includes('dall-e') || lowerID.includes('jimeng') || lowerID.includes('image-gen')) return 'image-gen';
  if (lowerID.includes('vision') || lowerID.includes('v-') || lowerID.endsWith('v')) return 'image-understanding';
  if (lowerID.includes('whisper') || lowerID.includes('speech')) return 'speech';
  if (lowerID.includes('tts') || lowerID.includes('audio')) return 'audio';
  if (lowerID.includes('video')) return 'video';

  // 默认为LLM
  return 'llm';
}

/**
 * 从LiteLLM模型ID推断capabilities
 */
export function getLiteLLMModelCapabilities(modelId: string, category: string): string[] {
  const lowerID = modelId.toLowerCase();
  const capabilities: string[] = [];

  if (category === 'llm') {
    capabilities.push('chat', 'completion');
    if (lowerID.includes('vision') || lowerID.includes('v-') || lowerID.endsWith('v')) {
      capabilities.push('vision');
    }
    if (lowerID.includes('thinking') || lowerID.includes('reasoning')) {
      capabilities.push('reasoning');
    }
    if (lowerID.includes('code') || lowerID.includes('codex')) {
      capabilities.push('coding');
    }
    if (lowerID.includes('128k') || lowerID.includes('256k')) {
      capabilities.push('long-context');
    }
  } else if (category === 'embedding') {
    capabilities.push('text-embedding');
  } else if (category === 'image-gen') {
    capabilities.push('image-generation');
  } else if (category === 'image-understanding') {
    capabilities.push('image-analysis', 'ocr');
  }

  return capabilities;
}
