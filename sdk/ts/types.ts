export interface Balance { amount:number; currency:string }
export interface Round { betID:number; active:boolean; amount:number; mode:string; payout:number; state:unknown[]; event?:string; payoutMultiplier:number }
export interface Receipt { balance:Balance; round?:Round }
export interface Session extends Receipt {
  config:{user:{id:string};betLevels:number[];gameModes:{mode:string;costMultiplier:number}[]}
}
export interface Client {
  exit():void
  authenticate(replacement?:string):Promise<Session>
  resume():Promise<Receipt|null>
  balance():Promise<{balance:Balance}>
  play(mode:string,amount:number):Promise<Receipt & {round:Round}>
  event(cursor:string):Promise<{event:string}>
  end():Promise<Receipt>
  replay(link:string):Promise<{state:unknown[];costMultiplier:number;payoutMultiplier:number}>
}
