import { createRoot } from 'react-dom/client'
import HelloWorld from './components/HelloWorld'
import { StrictMode } from 'react'
import Container from './components/Container'
import TodoList from '../todolist/components/TodoList'
import AlertButton from '../button/components/AlertButton'

createRoot(document.getElementById('root')!)
    .render(
        <StrictMode>
            <Container>
                <HelloWorld />
                <TodoList />
                <AlertButton text='Click Me!' message='BUAHAHAHAHAHAHA oyu hacked by me'/>
            </Container>
        </StrictMode>
    )
