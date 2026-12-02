import type { ApiClient } from '../../api/api';

export type ChatMessage = {
  id: string | number;
  text: string;
  author?: string;
};

export type ChatMessagesResult = {
  messages?: ChatMessage[];
};

export type ChatService = {
  getMessages: (roomId: string, signal: AbortSignal) => Promise<ChatMessagesResult>;
};

export function createChatService(api: ApiClient): ChatService {
  return {
    getMessages: (roomId, signal) =>
      api.get<ChatMessagesResult>(
        `/rooms/${encodeURIComponent(roomId)}/messages`,
        { signal, cacheTtlMs: 10_000 },
      ),
  };
}
