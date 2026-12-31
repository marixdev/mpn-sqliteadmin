import { afterEach, describe, expect, it, vi } from 'vitest'
import { API, connect, scopeFromURL } from './api'
const session = {site:'blog',name:'example',csrf:'fixture-csrf',canWrite:true,language:'en'}
afterEach(()=>vi.unstubAllGlobals())
describe('Panel-scoped client',()=>{
  it('rejects arbitrary paths and repeated scope parameters',()=>{
    expect(scopeFromURL('?site=blog&name=example')).toEqual({site:'blog',name:'example'})
    expect(scopeFromURL('?site=blog&name=../other')).toBeNull()
    expect(scopeFromURL('?site=blog&name=x&name=y')).toBeNull()
  })
  it('uses same-origin session and rejects scope mismatch',async()=>{
    const mock=vi.fn(async()=>new Response(JSON.stringify({...session,site:'other'}),{headers:{'Content-Type':'application/json'}}))
    vi.stubGlobal('fetch',mock)
    expect((await connect({site:'blog',name:'example'})).ok).toBe(false)
    expect(mock).toHaveBeenCalledWith('/databases/sqlite/session?site=blog&name=example',expect.objectContaining({credentials:'same-origin',redirect:'error'}))
  })
  it('sends CSRF and row token with no upstream password or endpoint',async()=>{
    const mock=vi.fn(async(_url:string,_init?:RequestInit)=>new Response(JSON.stringify({status:'ok'}),{headers:{'Content-Type':'application/json'}}))
    vi.stubGlobal('fetch',mock)
    const result=await new API(session).updateRow('items','opaque-key',[{column:'value',kind:'integer',text:'9007199254740993'}])
    expect(result.ok).toBe(true)
    const [url,init]=mock.mock.calls[0]
    expect(url).toBe('/databases/sqlite/api')
    expect(init?.credentials).toBe('same-origin')
    const body=init?.body as URLSearchParams
    expect(body.get('csrf')).toBe('fixture-csrf')
    expect(JSON.parse(body.get('params')!)).toEqual({tableName:'items',key:'opaque-key',changes:[{column:'value',kind:'integer',text:'9007199254740993'}]})
  })
  it('blocks writes in read-only sessions and oversized pagination',async()=>{
    const mock=vi.fn()
    vi.stubGlobal('fetch',mock)
    const api=new API({...session,canWrite:false})
    expect((await api.deleteRows('items',['key'])).ok).toBe(false)
    expect((await api.fetchTableData('items',{cases:[],logicalOperator:'and'},101,0)).ok).toBe(false)
    expect(mock).not.toHaveBeenCalled()
  })
})
