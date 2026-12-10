import { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import {
  readAuthFeedbackFromRouteState,
  type AuthFeedbackNotice,
} from './authFeedback';

export function useAuthRouteFeedback(): AuthFeedbackNotice | null {
  const location = useLocation();
  const navigate = useNavigate();

  const [authFeedback, setAuthFeedback] = useState<AuthFeedbackNotice | null>(
    () => readAuthFeedbackFromRouteState(location.state),
  );

  useEffect(() => {
    const incoming = readAuthFeedbackFromRouteState(location.state);
    if (!incoming) {
      return;
    }
    setAuthFeedback(incoming);
    navigate(location.pathname, { replace: true, state: null });
  }, [location.pathname, location.state, navigate]);

  return authFeedback;
}
