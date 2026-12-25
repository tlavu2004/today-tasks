const select = selector => document.querySelector(selector)
const form = select('#add')
const input = form.querySelector('input')
const list = select('ul')
const filters = [...document.querySelectorAll('nav button')]
const errorBox = select('[role=alert]')
let tasks = []
let filter = 0

select('time').textContent = new Date().toLocaleDateString('vi-VN', {
  weekday: 'long', day: 'numeric', month: 'long'
})

async function request(path, method = 'GET', data) {
  const response = await fetch('/tasks' + path, {
    method,
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(data)
  })
  if (response.status === 204) return
  const result = await response.json()
  if (!response.ok) throw new Error(result.error)
  return result
}

async function run(action) {
  select('main').inert = true
  errorBox.textContent = ''
  try {
    await action()
    render()
  } catch (error) {
    errorBox.textContent = error.message || 'Không thể kết nối. Vui lòng thử lại.'
  } finally {
    select('main').inert = false
  }
}

function row(task) {
  const item = select('template').content.firstElementChild.cloneNode(true)
  item.querySelector('span').textContent = task.title
  const check = item.querySelector('input')
  check.checked = task.completed
  check.onchange = () => {
    const completed = check.checked
    check.checked = task.completed
    run(async () => Object.assign(task, await request('/' + task.id, 'PATCH', {completed})))
  }
  item.querySelector('.edit').onclick = () => {
    const title = prompt('Sửa tên công việc', task.title)
    if (title !== null) run(async () => Object.assign(task, await request('/' + task.id, 'PATCH', {title})))
  }
  item.querySelector('.delete').onclick = () => {
    if (!confirm('Xóa “' + task.title + '”?')) return
    run(async () => {
      await request('/' + task.id, 'DELETE')
      tasks = tasks.filter(other => other.id !== task.id)
    })
  }
  return item
}

function render() {
  const done = tasks.filter(task => task.completed).length
  select('#summary').textContent = 'Đã xong ' + done + ' / ' + tasks.length + ' việc'
  select('progress').value = done / (tasks.length || 1)
  filters.forEach((button, index) => button.setAttribute('aria-pressed', index === filter))
  const visible = tasks.filter(task => !filter || task.completed === (filter === 2))
  list.replaceChildren(...visible.map(row))
  select('#empty').hidden = visible.length > 0
  select('#empty').textContent = ['Thêm công việc đầu tiên của bạn.', 'Không còn việc cần làm.', 'Chưa có việc nào hoàn thành.'][filter]
}

filters.forEach((button, index) => {
  button.onclick = () => {
    filter = index
    render()
  }
})

form.onsubmit = async event => {
  event.preventDefault()
  await run(async () => {
    const task = await request('', 'POST', {title: input.value})
    tasks.unshift(task)
    filter = 0
    form.reset()
  })
  input.focus()
}

run(async () => { tasks = await request('') })
