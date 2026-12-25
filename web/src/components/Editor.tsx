import {useState} from 'react'
import {useEditor,EditorContent} from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import {Markdown} from '@tiptap/markdown'
import {Bold,Italic,List,ListOrdered,Quote,Code2,Heading2,Undo2,Redo2} from 'lucide-react'
import type {LucideIcon} from 'lucide-react'
export default function Editor({value,onChange,label}:{value:string;onChange:(s:string)=>void;label:string}){
 const [source,setSource]=useState(false)
 const editor=useEditor({extensions:[StarterKit,Markdown],content:value,contentType:'markdown',editorProps:{attributes:{role:'textbox','aria-label':label,'aria-multiline':'true',class:'rich-content'}},onUpdate:({editor:e})=>onChange(e.getMarkdown())})
 const action=(Icon:LucideIcon,title:string,run:()=>void,active=false)=><button type="button" aria-label={title} title={title} className={active?'active':''} onClick={run}><Icon size={16}/></button>
 return <div className={'editor'+(source?' source':'')}><div className="editor-toolbar"><div className="editor-tools">{!source&&editor&&<>{action(Bold,'加粗',()=>{editor.chain().focus().toggleBold().run()},editor.isActive('bold'))}{action(Italic,'斜体',()=>{editor.chain().focus().toggleItalic().run()},editor.isActive('italic'))}<span className="tool-divider"/>{action(Heading2,'标题',()=>{editor.chain().focus().toggleHeading({level:2}).run()})}{action(List,'无序列表',()=>{editor.chain().focus().toggleBulletList().run()})}{action(ListOrdered,'有序列表',()=>{editor.chain().focus().toggleOrderedList().run()})}{action(Quote,'引用',()=>{editor.chain().focus().toggleBlockquote().run()})}{action(Code2,'代码块',()=>{editor.chain().focus().toggleCodeBlock().run()})}<span className="tool-divider"/>{action(Undo2,'撤销',()=>{editor.chain().focus().undo().run()})}{action(Redo2,'重做',()=>{editor.chain().focus().redo().run()})}</>}</div><button type="button" className={'source-toggle'+(source?' active':'')} onClick={()=>{if(source)editor?.commands.setContent(value,{contentType:'markdown'});setSource(!source)}}>{source?'富文本':'Markdown'}</button></div>{source?<textarea aria-label={label+' Markdown'} value={value} maxLength={60000} onChange={e=>onChange(e.target.value)} placeholder="支持 Markdown 格式，例如 - 完成事项"/>:<EditorContent editor={editor}/>}<div className="editor-foot">{value.length.toLocaleString()} 字符 <span>支持 Markdown</span></div></div>
}
