import React from 'react';
import { isRouteErrorResponse, useRouteError } from 'react-router-dom';
import './AppErrorBoundary.css';

interface ErrorFallbackViewProps {
  title: string;
  description: string;
  onReload: () => void;
  onGoHome: () => void;
}

const ErrorFallbackView: React.FC<ErrorFallbackViewProps> = ({
  title,
  description,
  onReload,
  onGoHome,
}) => (
  <main className="app-error-page" role="alert">
    <section className="app-error-card" aria-labelledby="app-error-title">
      <h1 id="app-error-title" className="app-error-title">
        {title}
      </h1>
      <p className="app-error-desc">{description}</p>
      <div className="app-error-actions">
        <button
          type="button"
          className="app-error-btn app-error-btn--primary"
          onClick={onReload}
        >
          刷新页面
        </button>
        <button
          type="button"
          className="app-error-btn app-error-btn--secondary"
          onClick={onGoHome}
        >
          返回首页
        </button>
      </div>
    </section>
  </main>
);

interface AppErrorBoundaryProps {
  children: React.ReactNode;
}

interface AppErrorBoundaryState {
  hasError: boolean;
}

export class AppErrorBoundary extends React.Component<
  AppErrorBoundaryProps,
  AppErrorBoundaryState
> {
  override state: AppErrorBoundaryState = {
    hasError: false,
  };

  static getDerivedStateFromError(): AppErrorBoundaryState {
    return { hasError: true };
  }

  override componentDidCatch(error: Error, info: React.ErrorInfo): void {
    console.error('应用渲染发生未捕获异常:', error, info.componentStack);
  }

  private handleReload = () => {
    window.location.reload();
  };

  private handleGoHome = () => {
    window.location.assign('/');
  };

  override render() {
    if (this.state.hasError) {
      return (
        <ErrorFallbackView
          title="页面加载遇到异常"
          description="应用运行出现意外错误，你可以尝试刷新当前页面或返回首页继续使用。"
          onReload={this.handleReload}
          onGoHome={this.handleGoHome}
        />
      );
    }

    return this.props.children;
  }
}

export const RouteErrorFallback: React.FC = () => {
  const error = useRouteError();

  let title = '页面暂时无法显示';
  let description =
    '当前路由在渲染过程中发生异常，请尝试刷新页面或返回首页重新进入。';

  if (isRouteErrorResponse(error)) {
    if (error.status === 404) {
      title = '未找到该页面';
      description = '你访问的页面地址不存在或已调整，请返回首页继续浏览。';
    } else {
      title = `页面请求异常（${error.status}）`;
      description =
        error.statusText || '加载页面资源时出现错误，请稍后重试或返回首页。';
    }
  }

  return (
    <ErrorFallbackView
      title={title}
      description={description}
      onReload={() => window.location.reload()}
      onGoHome={() => window.location.assign('/')}
    />
  );
};
