import { BrowserRouter, Routes, Route } from 'react-router-dom';
import App from './App';
import Student from './components/students';
import Faculty from './components/faculty';
import Fees from './components/fees';
import Marks from './components/Marks';
function MainRoute() {
  return (
    <BrowserRouter>
      <Routes>

      
        <Route path="/" element={<App />}>
          <Route path="student" element={<Student />} />
          <Route path="faculty" element={<Faculty />} />
          <Route path="fees" element={<Fees />} />
          <Route path="marks" element={<Marks />} />
        </Route>

      </Routes>
    </BrowserRouter>
  );
}

export default MainRoute;