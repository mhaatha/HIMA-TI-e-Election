import { useState, type FormEvent } from "react";

interface TodoFormProps {
    onAdd: (text: string) => void
}

function TodoForm({ onAdd }: TodoFormProps) {
    const [text, setText] = useState<string>("")

    const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault()
        if (text.trim()) {
            onAdd(text)
            setText("")
        }
    }

    return (
        <form onSubmit={handleSubmit}>
            <input
                type="text"
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder="Add a new todo..."
            />
            <button type="submit">Add</button>
        </form>
    )
}

export default TodoForm