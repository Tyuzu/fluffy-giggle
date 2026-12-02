import { createElement, clearAndMount } from '../../core/dom';
import type { ChatService } from '../../services/chat';
import type { RouteContext } from '../../types/types';

export function createMount(chat: ChatService) {
  return async (target: HTMLElement, ctx: RouteContext): Promise<() => void> => {
    const roomId = ctx.params.roomId ?? 'general';
    clearAndMount(target, createElement('section', { className: 'chat-room' },
      createElement('h1', null, `# ${roomId}`),
      createElement('div', { className: 'chat-status' }, 'Loading messages…'),
    ))

    let aborted = false;
    try {
      const result = await chat.getMessages(roomId, ctx.signal);
      if (aborted || ctx.signal.aborted) return () => { aborted = true; };
      const messages = result.messages ?? [];
      clearAndMount(target, createElement('section', { className: 'chat-room' },
        createElement('header', { className: 'chat-header' },
          createElement('p', { className: 'eyebrow' }, 'Chat room'),
          createElement('h1', null, `# ${roomId}`),
        ),
        createElement('div', { className: 'message-list' }, messages.length
          ? messages.map((message) => createElement('article', { className: 'message' },
              createElement('strong', null, message.author ?? 'Guest'),
              createElement('p', null, message.text),
            ))
          : createElement('p', { className: 'empty-copy' }, 'No messages yet.'),
        ),
      ))
    } catch (error) {
      if (ctx.signal.aborted) return () => { aborted = true; };
      clearAndMount(target, createElement('section', { className: 'chat-room' },
        createElement('h1', null, `# ${roomId}`),
        createElement('p', { className: 'empty-copy' }, error instanceof Error ? error.message : 'Unable to load chat'),
      ))
    }

    return () => { aborted = true; };
  };
}
