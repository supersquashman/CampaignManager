import type { Entity, StringMap } from '../../shared/types';

export type CharacterType = 'pc' | 'npc' | 'faction' | 'minion';

export const CHARACTER_TYPES: { value: CharacterType; label: string }[] = [
  { value: 'pc', label: 'Player character' },
  { value: 'npc', label: 'NPC' },
  { value: 'minion', label: 'Minion' },
];

export const STARTING_TOWNS: {value: string, label:string}[] = [
  {value:'pearl', label:'The Pearl'},
  {value:'mines', label:'The Mines'},
  {value:'fishtown', label:'Fishing Village'}
]

export const PARTY_ROLES: string[] = ['Face','Negotiator','DPS','Healing','Tank','Stealth','Thief']
export const ROLE_ORDINALITY: string[] = ['Primary','Secondary','Tertiary','Emergency']

export const MISSION_TYPES: string[] = ['Stealth','Diplomacy','Intrigue','Puzzle','Investigation','Combat','Exploration']

export const CHARACTER_CLASSES: string[] = ['Artificer','Barbarian','Bard','Cleric','Druid','Fighter','Monk','Paladin','Ranger','Rogue','Sorcerer','Warlock','Wizard']


// export interface Character extends Entity {
//     id: number;
//     name: string;
//     chartype: CharacterType;
//     race?: string;
//     class?: string;
//     PreferredMissions?: StringMap;
//     PartyRoles?: StringMap
//     ClassLevels?: StringMap;
// }

export type Character = {
  id: number;
  name: string;
  CharacterType: CharacterType;
  ClassLevels: Record<string, number>; // {class: level}
  PreferredMissions?: Record<string, string>; // {rankingNumber: missionType}
  PartyRoles?: Record<string, string>; // {rankString: roleString}
  Hometown?: string;
  StartingTown?: string;
  OwnerUserId?: number | null;
};

export type CharacterDraft = Omit<Character, 'id'>;
