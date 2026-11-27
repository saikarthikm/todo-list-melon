import './App.css'
import { useEffect, useState } from 'react';
import Logo from './Components/Logo';
import NoteForm from './Components/NoteForm';
import NoteList from './Components/NoteList';


function App() {

  const [notes, setNotes] = useState([]);
  useEffect(() => {
    fetch('http://localhost:8080/note-items')
      .then((res) => res.json())
      .then((data) => setNotes(data))
      .catch((err) => console.error('Failed to load notes:', err));
  }, []);

  return (
    <div className='app'>
      <div className='container'>
        <Logo />
        <NoteForm setNotes={setNotes} />
        <NoteList notes={notes} setNotes={setNotes} />
      </div>

    </div>
  )
}

export default App
