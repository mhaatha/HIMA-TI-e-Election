function Todo({ text, isCompleted, isDeleted }: { text: string, isCompleted: boolean, isDeleted: boolean }) {
    if (isDeleted) {
        return null
    } else {
        return (
            <li>
                {text}{isCompleted && '✅'}
            </li>
        )
    }
}

export default Todo