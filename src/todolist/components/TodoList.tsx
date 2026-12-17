import Todo from "./Todo"

function TodoList() {
    const data = [
        {
            id: 0,
            text: "Learn ReactJS",
            isCompleted: true,
            isDeleted: false
        },
        {
            id: 1,
            text: "Learn JavaScript",
            isCompleted: true,
            isDeleted: false
        },
        {
            id: 2,
            text: "Learn CSS",
            isCompleted: false,
            isDeleted: false
        }
    ]

    return (
        <ul>
            {data.map((todo) => (
                <Todo key={todo.id} {...todo} />
            ))}
        </ul>
    )
}

export default TodoList