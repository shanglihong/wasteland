import { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import {
  AUTH_ERROR_QUERY_PARAM,
  readAuthFeedbackFromSearch,
  type AuthFeedbackNotice,
} from './authFeedback';

export function useAuthRouteFeedback(): AuthFeedbackNotice | null {
  const location = useLocation();
  const navigate = useNavigate();

  const [authFeedback, setAuthFeedback] = useState<AuthFeedbackNotice | null>(
    null,
  );

  useEffect(() => {
    const incoming = readAuthFeedbackFromSearch(location.search);
    if (!incoming) {
      return;
    }

    setAuthFeedback(incoming);

    const nextParams = new URLSearchParams(location.search);
    nextParams.delete(AUTH_ERROR_QUERY_PARAM);
    const nextSearch = nextParams.toString();

    navigate(
      {
        pathname: location.pathname,
        search: nextSearch ? `?${nextSearch}` : '',
      },
      { replace: true },
    );
  }, [location.pathname, location.search, navigate]);

  return authFeedback;
}
