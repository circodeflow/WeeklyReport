import { useEffect, useState } from 'react'
import { Button, Input, Modal } from '@hi-ui/hiui'
import { api } from '../api/client'
import { ErrorBox, Empty, Notice } from './shared'
import type { User } from '../types'

interface Department {
  id: number
  name: string
}

export function DepartmentSelect({
  value,
  onChange,
}: {
  value: string
  onChange: (name: string) => void
}) {
  const [list, setList] = useState<Department[]>()
  const [error, setError] = useState('')
  function reload() {
    setError('')
    api<Department[]>('/departments')
      .then(setList)
      .catch((e) => setError(e.message))
  }
  useEffect(reload, [])
  const outdated = value && !list?.some((d) => d.name === value)
  return (
    <div>
      <label className="field">
        <span>
          所属部门 <small>选填</small>
        </span>
        <select
          aria-label="所属部门"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        >
          <option value="">
            {!list
              ? '加载部门中…'
              : list.length
                ? '不填写'
                : '暂无部门，可暂不填写'}
          </option>
          {outdated && (
            <option disabled value={value}>
              {value}
              {list ? '（已失效，请重新选择）' : ''}
            </option>
          )}
          {list?.map((d) => (
            <option key={d.id}>{d.name}</option>
          ))}
        </select>
      </label>
      <ErrorBox error={error} retry={reload} />
    </div>
  )
}

type Edit = {
  kind: 'create' | 'rename' | 'remove' | 'assign'
  id: number
  name: string
  label: string
}
export function DepartmentManager({
  users,
  onChange,
}: {
  users: User[]
  onChange: () => void
}) {
  const [list, setList] = useState<Department[]>([])
  const [edit, setEdit] = useState<Edit>()
  const [search, setSearch] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  function load() {
    setError('')
    api<Department[]>('/departments')
      .then(setList)
      .catch((e) => setError(e.message))
  }
  useEffect(load, [])
  const title = {
    create: '新增部门',
    rename: '重命名部门',
    remove: '删除部门',
    assign: '调整所属部门',
  }
  const matches = users.filter((u) =>
    (u.name + u.username + u.department)
      .toLowerCase()
      .includes(search.trim().toLowerCase()),
  )
  function open(e: Edit) {
    setEdit(e)
    setError('')
    setNotice('')
  }
  async function save() {
    if (!edit || busy) return
    const { kind, name, id } = edit
    const endpoint =
      kind === 'assign'
        ? '/admin/users/' + id + '/department'
        : '/admin/departments' + (id ? '/' + id : '')
    setBusy(true)
    setError('')
    try {
      await api(endpoint, {
        method: {
          create: 'POST',
          rename: 'PUT',
          remove: 'DELETE',
          assign: 'PATCH',
        }[kind],
        body: JSON.stringify({ name: name.trim() }),
      })
      setEdit(undefined)
      load()
      onChange()
      setNotice(title[kind] + '成功')
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }
  return (
    <div className="dep-manager">
      <div className="settings-intro">
        <p>
          注册和填写周报时可从以下部门中选择。调整部门不会改变已提交的周报。
        </p>
        <Button
          type="primary"
          onClick={() => open({ kind: 'create', id: 0, name: '', label: '' })}
        >
          新增部门
        </Button>
      </div>
      {!edit && <ErrorBox error={error} retry={load} />}
      {notice && <Notice>{notice}</Notice>}
      {!list.length && <Empty>暂无部门，新增后即可分配成员。</Empty>}
      {list.map((d) => {
        const count = users.filter((u) => u.department === d.name).length
        return (
          <div className="dep-row" key={d.id}>
            <strong>{d.name}</strong>
            <span>{count} 人</span>
            <Button
              appearance="link"
              onClick={() => open({ ...d, kind: 'rename', label: d.name })}
            >
              重命名
            </Button>
            <span title={count ? '请先转移该部门的成员' : '删除部门'}>
              <Button
                appearance="link"
                type="danger"
                disabled={count > 0}
                onClick={() => open({ ...d, kind: 'remove', label: d.name })}
              >
                删除
              </Button>
            </span>
          </div>
        )
      })}
      <div className="settings-intro dep-people">
        <h3>成员归属</h3>
        <Input
          aria-label="查找成员"
          placeholder="姓名、用户名或部门"
          value={search}
          onChange={(_, v) => setSearch(v)}
        />
      </div>
      {matches.map((u) => (
        <div key={u.id} className="dep-row">
          <strong>
            {u.name} <small>@{u.username}</small>
          </strong>
          <span>{u.department || '未分配'}</span>
          <Button
            appearance="link"
            onClick={() =>
              open({
                kind: 'assign',
                id: u.id,
                name: u.department,
                label: u.name,
              })
            }
          >
            调整部门
          </Button>
        </div>
      ))}
      {!matches.length && <Empty>没有匹配的成员</Empty>}
      <Modal
        visible={!!edit}
        title={edit ? title[edit.kind] : ''}
        confirmLoading={busy}
        confirmText={edit?.kind === 'remove' ? '确认删除' : '保存'}
        onCancel={() => {
          if (!busy) {
            setEdit(undefined)
            setError('')
          }
        }}
        onConfirm={save}
      >
        {edit && (
          <>
            <ErrorBox error={error} />
            {edit.kind === 'remove' ? (
              <p>确定删除「{edit.label}」？历史周报会保留原部门名称。</p>
            ) : edit.kind === 'assign' ? (
              <label className="field">
                {edit.label} 的所属部门
                <select
                  aria-label="成员所属部门"
                  value={edit.name}
                  onChange={(e) => setEdit({ ...edit, name: e.target.value })}
                >
                  <option value="">未分配</option>
                  {list.map((d) => (
                    <option key={d.id}>{d.name}</option>
                  ))}
                </select>
              </label>
            ) : (
              <label className="field">
                部门名称
                <Input
                  aria-label="部门名称"
                  maxLength={100}
                  value={edit.name}
                  onChange={(_, name) => setEdit({ ...edit, name })}
                />
              </label>
            )}
          </>
        )}
      </Modal>
    </div>
  )
}
