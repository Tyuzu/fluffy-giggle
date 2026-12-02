import { createElement } from '../core/dom';
import type { AppEvents } from '../types/types';
import type { PubSub } from '../state/pubsub';

export function createAuthButton(deps: {
  bus: PubSub<AppEvents>;
  onLogin: () => void;
  onLogout: () => void;
  initialAuthenticated: boolean;
}) {
  let authenticated = deps.initialAuthenticated;
  const button = createElement('button', {
    className: 'auth-button',
    type: 'button',
    onClick: () => authenticated ? deps.onLogout() : deps.onLogin(),
  }, authenticated ? 'Logout' : 'Login');

  const update = (value: boolean) => {
    authenticated = value;
    button.textContent = value ? 'Logout' : 'Login';
  };
  const unsubLogin = deps.bus.on('auth:login', () => update(true));
  const unsubLogout = deps.bus.on('auth:logout', () => update(false));

  return { el: button, destroy: () => { unsubLogin(); unsubLogout(); } };
}
