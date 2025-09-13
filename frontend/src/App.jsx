import './App.css'
import { useState } from 'react';
import Logo from './Components/Logo';
import NoteForm from './Components/NoteForm';
import NoteList from './Components/NoteList';


function App() {

  const [notes, setNotes] = useState([]);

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
