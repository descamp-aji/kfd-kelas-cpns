import React, { useState } from 'react';
import { Navbar, type ActiveView } from './components/Navbar';
import { AuthProvider } from './context/AuthContext';
import { AdminPaymentsPage } from './pages/AdminPaymentsPage';
import { CatalogPage } from './pages/CatalogPage';
import { CheckoutPage } from './pages/CheckoutPage';
import { ExamSimulatorPage } from './pages/ExamSimulatorPage';
import { LearningRoomPage } from './pages/LearningRoomPage';
import { LiveSessionsPage } from './pages/LiveSessionsPage';
import type { Course } from './types/api';

const AppShell: React.FC = () => {
  const [activeView, setActiveView] = useState<ActiveView>('catalog');
  const [selectedCourse, setSelectedCourse] = useState<Course | null>(null);

  const handleSelectCourse = (
    course: Course,
    target: 'checkout' | 'learning' | 'live' | 'exam',
  ) => {
    setSelectedCourse(course);
    setActiveView(target);
  };

  return (
    <div className="min-h-screen bg-slate-50">
      <Navbar activeView={activeView} onNavigate={setActiveView} />
      <main className="mx-auto max-w-6xl px-4 py-6">
        {activeView === 'catalog' && <CatalogPage onSelectCourse={handleSelectCourse} />}
        {activeView === 'checkout' && <CheckoutPage selectedCourse={selectedCourse} />}
        {activeView === 'learning' && <LearningRoomPage selectedCourse={selectedCourse} />}
        {activeView === 'live' && <LiveSessionsPage selectedCourse={selectedCourse} />}
        {activeView === 'exam' && <ExamSimulatorPage selectedCourse={selectedCourse} />}
        {activeView === 'admin' && <AdminPaymentsPage />}
      </main>
    </div>
  );
};

export const App: React.FC = () => (
  <AuthProvider>
    <AppShell />
  </AuthProvider>
);

export default App;
