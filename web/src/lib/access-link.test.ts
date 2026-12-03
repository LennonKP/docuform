import { describe, expect, it } from 'vitest'
import { clearAccessLink, parseAccessLink, readAccessLink, saveAccessLink } from './access-link'
function storage(): Storage {
  const data = new Map<string,string>()
  return {getItem:k=>data.get(k) || null,setItem:(k,v)=>{data.set(k,v)},removeItem:k=>{data.delete(k)},clear:()=>data.clear(),key:i=>Array.from(data.keys())[i] || null,get length(){return data.size}}
}
const hash = '#purpose=invite&token=' + 'A'.repeat(43)
describe('access links', () => {
 it('survives removal of the URL fragment and refresh in the same tab', () => {
   const s=storage();const link=readAccessLink(hash,s,1000)!
   expect(link.purpose).toBe('invite');expect(saveAccessLink(link,s)).toBe(true)
   expect(readAccessLink('',s,2000)).toEqual(link)
   clearAccessLink(s);expect(readAccessLink('',s,2000)).toBeNull()
 })
 it('does not revive expired, malformed or incomplete links',()=>{
   const s=storage();saveAccessLink(parseAccessLink(hash,1000)!,s)
   expect(readAccessLink('',s,1000+30*60*1000)).toBeNull()
   expect(readAccessLink('#purpose=invite',s,2000)).toBeNull()
   expect(parseAccessLink('#purpose=evil&token='+'A'.repeat(43))).toBeNull()
 })
 it('retains a new URL link instead of an old saved one',()=>{
   const s=storage();saveAccessLink(parseAccessLink(hash,1000)!,s)
   expect(readAccessLink('#purpose=reset&token='+'B'.repeat(43),s,2000)?.purpose).toBe('reset')
 })
 it('works from the original URL when storage is unavailable',()=>{
   const link=readAccessLink(hash,null,1000)!
   expect(link.purpose).toBe('invite');expect(saveAccessLink(link,null)).toBe(false)
   expect(readAccessLink('',null)).toBeNull()
 })
})
