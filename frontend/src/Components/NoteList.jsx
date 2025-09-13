// import { deleteNote } from "../apiServices";
import NoteItem from "./NoteItem"

import { deleteNote } from "../apiServices";

export default function NoteList({ notes, setNotes }) {
    function onDelete(id) {
        deleteNote(id)
            .then(() => {
                setNotes((prevNotes) => prevNotes.filter((note) => note.id !== id));
            })
            .catch((err) => {
                console.error("Failed to delete note:", err);
            });
    }

    function onUpdate(updatedNote) {
        setNotes((prevNotes) =>
            prevNotes.map((note) =>
                note.id === updatedNote.id ? updatedNote : note
            )
        );
    }

    return (
        <div>
            {notes.map((note) => (
                <NoteItem
                    key={note.id}
                    note={note}
                    onDelete={onDelete}
                    onUpdate={onUpdate} // ✅ Pass this to NoteItem
                />
            ))}
        </div>
    );
}
