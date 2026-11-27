// List all Notes
export async function fetchNotes() {
  const res = await fetch("http://localhost:8080/note-items");
  const data = await res.json();
  return data;
}

export async function createNote(content) {
  if (!content) return;
  const res = await fetch("http://localhost:8080/note-items", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(content),
  });
  const data = await res.json();
  // (() => console.log(data))();
  return data;
}

export async function editNote(id, updatedContent) {
  if (!id || !updatedContent?.content?.trim()) return;

  const res = await fetch(`http://localhost:8080/note-items/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(updatedContent),
  });

  const data = await res.json();
  return data;
}

export async function deleteNote(id) {
  const res = await fetch(`http://localhost:8080/note-items/${id}`, {
    method: "DELETE",
    headers: {
      "Content-Type": "application/json",
    },
  });
  if (res.ok) {
    // console.log(`Deleted note: with id: ${id}`);
  } else {
    console.error("Failed to delete note");
  }
}

export async function reorderNotes(ids) {
  await fetch("http://localhost:8080/note-items/reorder", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ids }),
  });
}
