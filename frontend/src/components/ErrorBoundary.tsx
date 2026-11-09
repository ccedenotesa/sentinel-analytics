import { Component, type ErrorInfo, type ReactNode } from 'react';

interface Props {
  children: ReactNode;
}

interface State {
  hasError: boolean;
  message: string;
}

export class ErrorBoundary extends Component<Props, State> {
  state: State = {
    hasError: false,
    message: '',
  };

  static getDerivedStateFromError(error: Error): State {
    return {
      hasError: true,
      message: error.message,
    };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('[UI] Unhandled render error:', error, info);
  }

  render() {
    if (this.state.hasError) {
      return (
        <div className="min-h-screen bg-[#0D1117] text-[#E6EDF3] flex items-center justify-center p-6">
          <div className="max-w-lg w-full bg-[#161B22] border border-[#FF4444]/40 rounded-lg p-6 space-y-3">
            <h1 className="text-lg font-bold text-[#FF4444]">Error al renderizar el dashboard</h1>
            <p className="text-sm text-[#8B949E] break-words">{this.state.message}</p>
            <button
              onClick={() => window.location.reload()}
              className="bg-[#1F6FEB] hover:bg-[#1F6FEB]/80 text-white text-sm px-4 py-2 rounded"
            >
              Recargar
            </button>
          </div>
        </div>
      );
    }

    return this.props.children;
  }
}
