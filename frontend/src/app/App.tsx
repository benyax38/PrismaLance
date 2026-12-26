import { Route, Routes } from 'react-router'
import HealthView from '../features/health/HealthView'
import DefaultLayout from '../layouts/DefaultLayout'

export default function App() {
  return (
    <DefaultLayout>
      <Routes>
        <Route path="/" element={<HealthView />} />
      </Routes>
    </DefaultLayout>
  )
}
