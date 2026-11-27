import { useState } from "react";
import { createNote } from "../apiServices";

export default function NoteForm({ setNotes }) {

    const [noteText, setNoteText] = useState('');


    const handleSubmit = (e) => {
        e.preventDefault();
        if (noteText.trim() === '') return;
        createNote({ content: noteText }).then(newNote => {
            setNotes(prev => [...(prev || []), newNote]);
            // { noteText != '' && console.log("Note added:", noteText); }
            setNoteText('');
        });
    };

    return (
        <form onSubmit={handleSubmit}>
            <input
                id="note-input"
                type="text"
                value={noteText}
                onChange={(e) => setNoteText(e.target.value)}
                placeholder="Add a note..."

            />
            <button type="submit" onClick={handleSubmit}>Add</button>
        </form>
    );
}