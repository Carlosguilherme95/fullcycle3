import React, { useState } from 'react';
import OrderList from './components/OrderList';
import CreateOrderForm from './components/CreateOrderForm';
import './App.css';

const App: React.FC = () => {
  const [refreshKey, setRefreshKey] = useState(0);

  const handleOrderCreated = () => {
    setRefreshKey(prev => prev + 1);
  };

  return (
    <div className="min-h-screen bg-gray-100">
      <header className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center py-6">
            <div>
              <h1 className="text-3xl font-bold text-gray-900">
                Sistema de Orders
              </h1>
              <p className="mt-1 text-sm text-gray-500">
                FullCycle 3 - Gerenciamento de Orders
              </p>
            </div>
            <div className="flex items-center space-x-4">
              <div className="text-sm text-gray-500">
                <span className="font-medium">Status:</span>
                <span className="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                  Online
                </span>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
                  {/* Formulário de criação de orders */}
        <div className="lg:col-span-1">
          <CreateOrderForm onOrderCreated={handleOrderCreated} />
        </div>

        {/* Lista de orders existentes */}
        <div className="lg:col-span-2">
          <OrderList key={refreshKey} />
        </div>
        </div>

        {/* Informações sobre as APIs disponíveis */}
        <div className="mt-12 bg-white shadow-md rounded-lg p-6">
          <h2 className="text-xl font-semibold text-gray-800 mb-4">
            Informações das APIs
          </h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="border-l-4 border-blue-500 pl-4">
              <h3 className="font-medium text-gray-900">REST API</h3>
              <p className="text-sm text-gray-600 mt-1">
                Porta: 8080
              </p>
              <p className="text-sm text-gray-600">
                Endpoints: GET/POST /order
              </p>
            </div>
            <div className="border-l-4 border-green-500 pl-4">
              <h3 className="font-medium text-gray-900">GraphQL</h3>
              <p className="text-sm text-gray-600 mt-1">
                Porta: 8080
              </p>
              <p className="text-sm text-gray-600">
                Playground: /graphql
              </p>
            </div>
            <div className="border-l-4 border-purple-500 pl-4">
              <h3 className="font-medium text-gray-900">gRPC</h3>
              <p className="text-sm text-gray-600 mt-1">
                Porta: 50051
              </p>
              <p className="text-sm text-gray-600">
                Serviço: OrderService
              </p>
            </div>
          </div>
        </div>
      </main>

      <footer className="bg-white border-t border-gray-200 mt-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <p className="text-center text-sm text-gray-500">
            © 2024 FullCycle 3 - Sistema de Orders. Desenvolvido com Go, React e TypeScript.
          </p>
        </div>
      </footer>
    </div>
  );
};

export default App; 