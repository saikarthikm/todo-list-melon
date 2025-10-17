import { editNote } from "../apiServices";
import { useState } from "react";

export default function NoteItem({ note, onDelete, onUpdate, isDragging, listeners, attributes }) {
    const [isEditing, setIsEditing] = useState(false);
    const [editText, setEditText] = useState(note.content);

    const handleSave = async () => {
        if (!editText.trim()) return;
        const updated = await editNote(note.id, { content: editText });
        onUpdate(updated);
        setIsEditing(false);
    };

    return (
        <div
            className="note-item"
            style={{
                display: "flex",
                alignItems: "center",
                border: isDragging ? "2px solid #3b82f6" : "",
                borderRadius: "8px",
                padding: "8px",
                marginBottom: "8px",
                transition: "border 0.2s ease",
            }}
        >
            {/* Drag Handle (only this part is draggable) */}
            <div
                {...attributes}
                {...listeners}
                style={{
                    cursor: isDragging ? "grabbing" : "grab",
                    padding: "0 8px",
                    display: "flex",
                    alignItems: "center",
                    userSelect: "none",
                }}
            >
                {/* 3 Bars Grip */}
                <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth="1.5" stroke="currentColor" className="size-6">
                    <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 6.75h16.5M3.75 12h16.5m-16.5 5.25h16.5" />
                </svg>

            </div>

            {/* Note Content */}
            <div style={{ flex: 1 }}>
                {isEditing ? (
                    <input
                        id="note-input"
                        value={editText}
                        onChange={(e) => setEditText(e.target.value)}
                        onKeyDown={(e) => {
                            if (e.key === "Enter" && editText.trim()) {
                                handleSave();
                            } else if (e.key === "Escape") {
                                setEditText(note.content);
                                setIsEditing(false);
                            }
                        }}
                        onBlur={handleSave}
                        autoFocus
                    />
                ) : (
                    <p>{note.content}</p>
                )}
            </div>

            {/* Action Buttons */}
            <div className="note-buttons" style={{ display: "flex", gap: "6px" }}>
                <button onClick={() => setIsEditing(true)}>
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth="1.5" stroke="currentColor" className="size-6">
                        <path strokeLinecap="round" strokeLinejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10" />
                    </svg>

                </button>
                <button onClick={() => onDelete(note.id)}>
                    <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth="1.5" stroke="currentColor" className="size-6">
                        <path strokeLinecap="round" strokeLinejoin="round" d="m20.25 7.5-.625 10.632a2.25 2.25 0 0 1-2.247 2.118H6.622a2.25 2.25 0 0 1-2.247-2.118L3.75 7.5m6 4.125 2.25 2.25m0 0 2.25 2.25M12 13.875l2.25-2.25M12 13.875l-2.25 2.25M3.375 7.5h17.25c.621 0 1.125-.504 1.125-1.125v-1.5c0-.621-.504-1.125-1.125-1.125H3.375c-.621 0-1.125.504-1.125 1.125v1.5c0 .621.504 1.125 1.125 1.125Z" />
                    </svg>

                </button>
            </div>
        </div >
    );
}
