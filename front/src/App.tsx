import { useEffect, useState } from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { useAppStore } from './stores/appStore';
import Header from './components/layout/Header';
import HomePage from './pages/HomePage';
import ProcessingPage from './pages/ProcessingPage';
import SummaryPage from './pages/SummaryPage';
import CookiePage from './pages/CookiePage';

function App() {
  const { fetchVideos } = useAppStore();
  const [initialized, setInitialized] = useState(false);

  useEffect(() => {
    // Fetch videos on app load
    fetchVideos().finally(() => setInitialized(true));
  }, []);

  if (!initialized) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
      </div>
    );
  }

  return (
    <BrowserRouter>
      <div className="min-h-screen bg-background">
        <Header />
        <main className="container mx-auto px-4 py-8">
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/processing/:jobId" element={<ProcessingPage />} />
            <Route path="/summary/:videoId" element={<SummaryPage />} />
            <Route path="/cookies" element={<CookiePage />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  );
}

export default App;
