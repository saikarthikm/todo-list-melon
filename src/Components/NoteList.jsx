import {
    DndContext,
    closestCenter,
    PointerSensor,
    useSensor,
    useSensors,
} from "@dnd-kit/core";
import {
    SortableContext,
    useSortable,
    arrayMove,
    verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";

import NoteItem from "./NoteItem";
import { deleteNote, reorderNotes } from "../apiServices";

function SortableNoteItem({ note, onDelete, onUpdate }) {
    const {
        attributes,
        listeners,
        setNodeRef,
        transform,
        transition,
        isDragging,
    } = useSortable({ id: note.id });

    const style = {
        transform: CSS.Transform.toString(transform),
        transition,
    };


    return (
        <div ref={setNodeRef} style={style}>
            <NoteItem note={note}
                onDelete={onDelete}
                onUpdate={onUpdate}
                isDragging={isDragging}
                listeners={listeners}
                attributes={attributes}
            />
        </div>
    );
}

export default function NoteList({ notes, setNotes }) {
    const sensors = useSensors(useSensor(PointerSensor));

    function onDelete(id) {
        deleteNote(id)
            .then(() => {
                setNotes((prev) => prev.filter((n) => n.id !== id));
            })
            .catch((err) => console.error("Failed to delete note:", err));
    }

    function onUpdate(updatedNote) {
        setNotes((prev) =>
            prev.map((n) => (n.id === updatedNote.id ? updatedNote : n))
        );
    }

    async function handleDragEnd(event) {
        const { active, over } = event;
        if (!over || active.id === over.id) return;

        const oldIndex = notes.findIndex((n) => n.id === active.id);
        const newIndex = notes.findIndex((n) => n.id === over.id);

        const newNotes = arrayMove(notes, oldIndex, newIndex);
        setNotes(newNotes);

        // Persist order in backend
        await reorderNotes(newNotes.map((n) => n.id));
    }

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragEnd={handleDragEnd}
        >
            <SortableContext items={(notes || []).map((n) => n.id)} strategy={verticalListSortingStrategy}>
                {(notes || []).map((note) => (
                    <SortableNoteItem
                        key={note.id}
                        note={note}
                        onDelete={onDelete}
                        onUpdate={onUpdate}
                    />
                ))}
            </SortableContext>
        </DndContext>
    );
}