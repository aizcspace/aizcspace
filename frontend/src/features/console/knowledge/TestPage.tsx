/**
 * Knowledge API Test Page
 * 用于测试知识库 API 功能
 */

import { useState, useEffect } from 'react';
import {
  createKnowledgeBase,
  fetchKnowledgeBases,
  fetchKnowledgeBase,
  updateKnowledgeBase,
  deleteKnowledgeBase,
  uploadDocument,
  fetchDocuments,
  deleteDocument,
  searchKnowledgeBase,
  type KnowledgeBase,
  type Document,
  type SearchResult,
} from './api/knowledgeApi';

export function KnowledgeTestPage() {
  const [kbs, setKbs] = useState<KnowledgeBase[]>([]);
  const [selectedKB, setSelectedKB] = useState<KnowledgeBase | null>(null);
  const [documents, setDocuments] = useState<Document[]>([]);
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);

  // Form states
  const [kbName, setKbName] = useState('');
  const [kbDescription, setKbDescription] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);

  // Load knowledge bases on mount
  useEffect(() => {
    loadKnowledgeBases();
  }, []);

  const showMessage = (msg: string) => {
    setMessage(msg);
    setTimeout(() => setMessage(null), 3000);
  };

  const loadKnowledgeBases = async () => {
    setLoading(true);
    setError(null);
    try {
      const result = await fetchKnowledgeBases();
      setKbs(result.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load knowledge bases');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateKB = async () => {
    if (!kbName.trim()) return;
    setLoading(true);
    setError(null);
    try {
      const kb = await createKnowledgeBase({
        name: kbName,
        description: kbDescription,
      });
      setKbs([kb, ...kbs]);
      setKbName('');
      setKbDescription('');
      showMessage(`Knowledge base "${kb.name}" created successfully!`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create knowledge base');
    } finally {
      setLoading(false);
    }
  };

  const handleSelectKB = async (kb: KnowledgeBase) => {
    setSelectedKB(kb);
    setLoading(true);
    try {
      const [kbDetail, docsResult] = await Promise.all([
        fetchKnowledgeBase(kb.id),
        fetchDocuments(kb.id),
      ]);
      setSelectedKB(kbDetail);
      setDocuments(docsResult.items);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load knowledge base details');
    } finally {
      setLoading(false);
    }
  };

  const handleUpdateKB = async () => {
    if (!selectedKB) return;
    setLoading(true);
    try {
      const updated = await updateKnowledgeBase(selectedKB.id, {
        name: selectedKB.name,
        description: selectedKB.description,
      });
      setSelectedKB(updated);
      setKbs(kbs.map(kb => kb.id === updated.id ? updated : kb));
      showMessage('Knowledge base updated successfully!');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update knowledge base');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteKB = async (kbId: string) => {
    if (!confirm('Are you sure you want to delete this knowledge base?')) return;
    setLoading(true);
    try {
      await deleteKnowledgeBase(kbId);
      setKbs(kbs.filter(kb => kb.id !== kbId));
      if (selectedKB?.id === kbId) {
        setSelectedKB(null);
        setDocuments([]);
      }
      showMessage('Knowledge base deleted successfully!');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete knowledge base');
    } finally {
      setLoading(false);
    }
  };

  const handleUploadDocument = async () => {
    if (!selectedKB || !selectedFile) return;
    setLoading(true);
    try {
      const doc = await uploadDocument(selectedKB.id, selectedFile);
      setDocuments([doc, ...documents]);
      setSelectedFile(null);
      showMessage(`Document "${doc.name}" uploaded successfully!`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to upload document');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteDocument = async (docId: string) => {
    if (!confirm('Are you sure you want to delete this document?')) return;
    setLoading(true);
    try {
      await deleteDocument(docId);
      setDocuments(documents.filter(doc => doc.id !== docId));
      showMessage('Document deleted successfully!');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete document');
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = async () => {
    if (!selectedKB || !searchQuery.trim()) return;
    setLoading(true);
    try {
      const result = await searchKnowledgeBase({
        knowledge_base_id: selectedKB.id,
        query: searchQuery,
        top_k: 5,
      });
      setSearchResults(result.results);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Search failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="p-6 max-w-6xl mx-auto">
      <h1 className="text-3xl font-bold mb-6">Knowledge API Test Page</h1>

      {message && (
        <div className="mb-4 p-3 bg-green-100 text-green-800 rounded">
          {message}
        </div>
      )}

      {error && (
        <div className="mb-4 p-3 bg-red-100 text-red-800 rounded">
          {error}
          <button
            onClick={() => setError(null)}
            className="ml-2 text-red-600 hover:text-red-800"
          >
            ✕
          </button>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left Panel - Knowledge Base List */}
        <div className="space-y-4">
          <div className="bg-white p-4 rounded-lg shadow">
            <h2 className="text-xl font-semibold mb-4">Create Knowledge Base</h2>
            <div className="space-y-3">
              <input
                type="text"
                placeholder="Knowledge Base Name"
                value={kbName}
                onChange={(e) => setKbName(e.target.value)}
                className="w-full px-3 py-2 border rounded"
              />
              <textarea
                placeholder="Description (optional)"
                value={kbDescription}
                onChange={(e) => setKbDescription(e.target.value)}
                className="w-full px-3 py-2 border rounded"
                rows={2}
              />
              <button
                onClick={handleCreateKB}
                disabled={loading || !kbName.trim()}
                className="w-full px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 disabled:opacity-50"
              >
                {loading ? 'Creating...' : 'Create Knowledge Base'}
              </button>
            </div>
          </div>

          <div className="bg-white p-4 rounded-lg shadow">
            <div className="flex justify-between items-center mb-4">
              <h2 className="text-xl font-semibold">Knowledge Bases</h2>
              <button
                onClick={loadKnowledgeBases}
                disabled={loading}
                className="px-3 py-1 text-sm bg-gray-200 rounded hover:bg-gray-300"
              >
                Refresh
              </button>
            </div>
            <div className="space-y-2">
              {kbs.map((kb) => (
                <div
                  key={kb.id}
                  onClick={() => handleSelectKB(kb)}
                  className={`p-3 border rounded cursor-pointer transition-colors ${
                    selectedKB?.id === kb.id
                      ? 'bg-blue-50 border-blue-500'
                      : 'hover:bg-gray-50'
                  }`}
                >
                  <div className="flex justify-between items-start">
                    <div>
                      <h3 className="font-medium">{kb.name}</h3>
                      <p className="text-sm text-gray-500">{kb.description}</p>
                      <div className="text-xs text-gray-400 mt-1">
                        Status: {kb.status} | Docs: {kb.stats.document_count}
                      </div>
                    </div>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        handleDeleteKB(kb.id);
                      }}
                      className="text-red-500 hover:text-red-700 text-sm"
                    >
                      Delete
                    </button>
                  </div>
                </div>
              ))}
              {kbs.length === 0 && (
                <p className="text-gray-500 text-center py-4">No knowledge bases yet</p>
              )}
            </div>
          </div>
        </div>

        {/* Right Panel - Selected KB Details */}
        <div className="space-y-4">
          {selectedKB ? (
            <>
              <div className="bg-white p-4 rounded-lg shadow">
                <h2 className="text-xl font-semibold mb-4">Knowledge Base Details</h2>
                <div className="space-y-3">
                  <div>
                    <label className="block text-sm font-medium text-gray-700">Name</label>
                    <input
                      type="text"
                      value={selectedKB.name}
                      onChange={(e) =>
                        setSelectedKB({ ...selectedKB, name: e.target.value })
                      }
                      className="w-full px-3 py-2 border rounded"
                    />
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-700">Description</label>
                    <textarea
                      value={selectedKB.description}
                      onChange={(e) =>
                        setSelectedKB({ ...selectedKB, description: e.target.value })
                      }
                      className="w-full px-3 py-2 border rounded"
                      rows={2}
                    />
                  </div>
                  <div className="text-sm text-gray-500">
                    <p>ID: {selectedKB.id}</p>
                    <p>Status: {selectedKB.status}</p>
                    <p>Documents: {selectedKB.stats.document_count}</p>
                    <p>Chunks: {selectedKB.stats.chunk_count}</p>
                    <p>Created: {new Date(selectedKB.created_at).toLocaleString()}</p>
                  </div>
                  <button
                    onClick={handleUpdateKB}
                    disabled={loading}
                    className="w-full px-4 py-2 bg-green-600 text-white rounded hover:bg-green-700 disabled:opacity-50"
                  >
                    {loading ? 'Updating...' : 'Update Knowledge Base'}
                  </button>
                </div>
              </div>

              <div className="bg-white p-4 rounded-lg shadow">
                <h2 className="text-xl font-semibold mb-4">Upload Document</h2>
                <div className="space-y-3">
                  <input
                    type="file"
                    onChange={(e) => setSelectedFile(e.target.files?.[0] || null)}
                    className="w-full"
                  />
                  {selectedFile && (
                    <p className="text-sm text-gray-600">
                      Selected: {selectedFile.name} ({(selectedFile.size / 1024).toFixed(2)} KB)
                    </p>
                  )}
                  <button
                    onClick={handleUploadDocument}
                    disabled={loading || !selectedFile}
                    className="w-full px-4 py-2 bg-purple-600 text-white rounded hover:bg-purple-700 disabled:opacity-50"
                  >
                    {loading ? 'Uploading...' : 'Upload Document'}
                  </button>
                </div>
              </div>

              <div className="bg-white p-4 rounded-lg shadow">
                <h2 className="text-xl font-semibold mb-4">Documents</h2>
                <div className="space-y-2 max-h-60 overflow-y-auto">
                  {documents.map((doc) => (
                    <div
                      key={doc.id}
                      className="p-3 border rounded flex justify-between items-center"
                    >
                      <div>
                        <p className="font-medium">{doc.name}</p>
                        <p className="text-xs text-gray-500">
                          {doc.type} | {(doc.size / 1024).toFixed(2)} KB | {doc.status}
                        </p>
                      </div>
                      <button
                        onClick={() => handleDeleteDocument(doc.id)}
                        className="text-red-500 hover:text-red-700 text-sm"
                      >
                        Delete
                      </button>
                    </div>
                  ))}
                  {documents.length === 0 && (
                    <p className="text-gray-500 text-center py-4">No documents yet</p>
                  )}
                </div>
              </div>

              <div className="bg-white p-4 rounded-lg shadow">
                <h2 className="text-xl font-semibold mb-4">Search</h2>
                <div className="space-y-3">
                  <div className="flex gap-2">
                    <input
                      type="text"
                      placeholder="Enter search query..."
                      value={searchQuery}
                      onChange={(e) => setSearchQuery(e.target.value)}
                      className="flex-1 px-3 py-2 border rounded"
                      onKeyPress={(e) => e.key === 'Enter' && handleSearch()}
                    />
                    <button
                      onClick={handleSearch}
                      disabled={loading || !searchQuery.trim()}
                      className="px-4 py-2 bg-indigo-600 text-white rounded hover:bg-indigo-700 disabled:opacity-50"
                    >
                      {loading ? 'Searching...' : 'Search'}
                    </button>
                  </div>
                  {searchResults.length > 0 && (
                    <div className="space-y-2 max-h-60 overflow-y-auto">
                      <p className="text-sm text-gray-600">
                        Found {searchResults.length} results
                      </p>
                      {searchResults.map((result, index) => (
                        <div key={result.chunk_id} className="p-3 border rounded bg-gray-50">
                          <div className="flex justify-between items-start">
                            <span className="text-xs font-medium text-blue-600">
                              #{index + 1} Score: {result.score.toFixed(3)}
                            </span>
                          </div>
                          <p className="text-sm mt-1 line-clamp-3">{result.content}</p>
                          <p className="text-xs text-gray-500 mt-1">
                            From: {result.document_name}
                          </p>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            </>
          ) : (
            <div className="bg-white p-8 rounded-lg shadow text-center">
              <p className="text-gray-500">Select a knowledge base to view details</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
