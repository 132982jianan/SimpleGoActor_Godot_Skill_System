import { Tables } from './gen/schema';
import tbGlobalConfig from './json/tbglobalconfig.json';
import tbRandomNameConfig from './json/tbrandomnameconfig.json';
import tbTagConfig from './json/tbtagconfig.json';
import tbHeroConfig from './json/tbheroconfig.json';
import tbHeroLevelConfig from './json/tbherolevelconfig.json';
import tbAbilityConfig from './json/tbabilityconfig.json';
import tbStatusConfig from './json/tbstatusconfig.json';
import tbEffectConfig from './json/tbeffectconfig.json';
import tbProjectileConfig from './json/tbprojectileconfig.json';
import tbMagicFieldConfig from './json/tbmagicfieldconfig.json';
import tbTalentConfig from './json/tbtalentconfig.json';
import tbMapConfig from './json/tbmapconfig.json';
import tbMonsterConfig from './json/tbmonsterconfig.json';

const JSON_MAP: Record<string, unknown> = {
  tbglobalconfig: tbGlobalConfig,
  tbrandomnameconfig: tbRandomNameConfig,
  tbtagconfig: tbTagConfig,
  tbheroconfig: tbHeroConfig,
  tbherolevelconfig: tbHeroLevelConfig,
  tbabilityconfig: tbAbilityConfig,
  tbstatusconfig: tbStatusConfig,
  tbeffectconfig: tbEffectConfig,
  tbprojectileconfig: tbProjectileConfig,
  tbmagicfieldconfig: tbMagicFieldConfig,
  tbtalentconfig: tbTalentConfig,
  tbmapconfig: tbMapConfig,
  tbmonsterconfig: tbMonsterConfig,
};

export const lubanTables = new Tables((file: string) => {
  const data = JSON_MAP[file];
  if (!data) {
    throw new Error(`Missing Luban JSON table: ${file}`);
  }
  return data;
});

export interface ParsedWall {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface ParsedPortal {
  id: number;
  x: number;
  y: number;
  targetMapId: number;
  targetX: number;
  targetY: number;
  label: string;
}

export function parseMapWalls(walls: string[] | undefined): ParsedWall[] {
  if (!walls) return [];
  const out: ParsedWall[] = [];
  for (const raw of walls) {
    const p = raw.trim().split(':');
    if (p.length >= 4) {
      out.push({ x: Number(p[0]), y: Number(p[1]), w: Number(p[2]), h: Number(p[3]) });
    }
  }
  return out;
}

export function parseMapPortals(portals: string[] | undefined): ParsedPortal[] {
  if (!portals) return [];
  const out: ParsedPortal[] = [];
  for (const raw of portals) {
    const p = raw.trim().split(':');
    if (p.length >= 7) {
      out.push({
        id: Number(p[0]),
        x: Number(p[1]),
        y: Number(p[2]),
        targetMapId: Number(p[3]),
        targetX: Number(p[4]),
        targetY: Number(p[5]),
        label: p.slice(6).join(':'),
      });
    }
  }
  return out;
}

export function generateRandomNickname(): string {
  const list = lubanTables.TbRandomNameConfig.getDataList();
  const prefixes = list.filter((it) => it.partType === 1);
  const suffixes = list.filter((it) => it.partType === 2);
  if (prefixes.length === 0 || suffixes.length === 0) {
    return `冒险者${Math.floor(1000 + Math.random() * 9000)}`;
  }
  const p = prefixes[Math.floor(Math.random() * prefixes.length)].text;
  const s = suffixes[Math.floor(Math.random() * suffixes.length)].text;
  return `${p}${s}`;
}
