// Example component showing AI Chat with TanStack Query
import { useState } from 'react';
import { useAIModels, useChatCompletion } from '@/hooks/useAIModels';
import { useCurrentUser } from '@/hooks/useAuthQuery';

export function AIChatExample() {
  const [selectedModel, setSelectedModel] = useState('gpt-4o');
  const [message, setMessage] = useState('');
  const [response, setResponse] = useState('');

  const { data: modelsData, isLoading: isLoadingModels } = useAIModels();
  const { data: user } = useCurrentUser();
  const chatMutation = useChatCompletion();

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!message.trim()) return;

    try {
      const result = await chatMutation.mutateAsync({
        model: selectedModel,
        message: message,
      });
      setResponse(result.choices?.[0]?.message?.content || '');
    } catch (error) {
      console.error('Chat failed:', error);
    }
  };

  if (isLoadingModels) {
    return <div>Loading models...</div>;
  }

  return (
    <div className="p-4 max-w-2xl mx-auto">
      <h2 className="text-2xl font-bold mb-4">AI Chat Example</h2>

      {user && (
        <div className="mb-4 text-sm text-gray-600">
          Logged in as: {user.email}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm font-medium mb-1">Model</label>
          <select
            value={selectedModel}
            onChange={(e) => setSelectedModel(e.target.value)}
            className="w-full border rounded px-3 py-2"
          >
            {modelsData?.data.map((model) => (
              <option key={model.id} value={model.id}>
                {model.name} - {model.provider}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium mb-1">Message</label>
          <textarea
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            className="w-full border rounded px-3 py-2 h-32"
            placeholder="Type your message..."
          />
        </div>

        <button
          type="submit"
          disabled={chatMutation.isPending}
          className="bg-blue-500 text-white px-4 py-2 rounded disabled:opacity-50"
        >
          {chatMutation.isPending ? 'Sending...' : 'Send'}
        </button>
      </form>

      {response && (
        <div className="mt-6 p-4 bg-gray-100 rounded">
          <h3 className="font-medium mb-2">Response:</h3>
          <p className="whitespace-pre-wrap">{response}</p>
        </div>
      )}

      {chatMutation.data && (
        <div className="mt-4 text-sm text-gray-600">
          Tokens used: {chatMutation.data.usage.total_tokens}
        </div>
      )}
    </div>
  );
}
