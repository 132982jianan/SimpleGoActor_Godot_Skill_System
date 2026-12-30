import * as $protobuf from "protobufjs";
import Long = require("long");
/** Namespace simplegoactor. */
export namespace simplegoactor {

    /** Namespace client. */
    namespace client {

        /** MsgId enum. */
        enum MsgId {
            MSG_ID_NONE = 0,
            HEART_REQ = 101,
            HEART_RESP = 102,
            PLAYER_LOGIN_REQ = 103,
            PLAYER_LOGIN_RESP = 104,
            CREATE_ROLE_REQ = 105,
            CREATE_ROLE_RESP = 106,
            PLAYER_INFO_PUSH = 150,
            ACCOUNT_KICKED_PUSH = 152,
            CLOCK_SYNC_PUSH = 154,
            GET_HERO_PROFILE_REQ = 201,
            GET_HERO_PROFILE_RESP = 202,
            SWITCH_HERO_REQ = 203,
            SWITCH_HERO_RESP = 204,
            ALLOCATE_ATTR_REQ = 205,
            ALLOCATE_ATTR_RESP = 206,
            LEARN_TALENT_REQ = 207,
            LEARN_TALENT_RESP = 208,
            RESET_TALENT_REQ = 209,
            RESET_TALENT_RESP = 210,
            MAP_ENTER_REQ = 301,
            MAP_ENTER_RESP = 302,
            MAP_CHANGE_MAP_REQ = 303,
            MAP_CHANGE_MAP_RESP = 304,
            MAP_CREATE_PRIVATE_REQ = 305,
            MAP_CREATE_PRIVATE_RESP = 306,
            MAP_JOIN_PRIVATE_REQ = 307,
            MAP_JOIN_PRIVATE_RESP = 308,
            MAP_LIST_REQ = 309,
            MAP_LIST_RESP = 310,
            MAP_MOVE_REQ = 311,
            MAP_MOVE_RESP = 312,
            MAP_RESPAWN_REQ = 313,
            MAP_RESPAWN_RESP = 314,
            MAP_SPAWN_UNIT_REQ = 315,
            MAP_SPAWN_UNIT_RESP = 316,
            MAP_TOGGLE_PVP_CAMP_REQ = 317,
            MAP_TOGGLE_PVP_CAMP_RESP = 318,
            MAP_ENTITY_CHANGE_PUSH = 350,
            MAP_MOVE_PUSH = 352,
            MAP_ENTITY_STAT_PUSH = 354,
            MAP_SWITCH_PUSH = 356,
            MAP_CAST_ABILITY_REQ = 401,
            MAP_CAST_ABILITY_RESP = 402,
            MAP_CANCEL_ABILITY_REQ = 403,
            MAP_CANCEL_ABILITY_RESP = 404,
            MAP_GAS_DEBUG_SUB_REQ = 405,
            MAP_GAS_DEBUG_SUB_RESP = 406,
            MAP_ABILITY_STATE_PUSH = 450,
            MAP_COMBAT_HIT_PUSH = 452,
            MAP_CUE_PUSH = 454,
            MAP_PROJECTILE_PUSH = 456,
            MAP_MAGIC_FIELD_PUSH = 458,
            MAP_STATUS_CHANGE_PUSH = 460,
            MAP_TAG_CHANGE_PUSH = 462,
            MAP_GAS_DEBUG_PUSH = 464,
            MAP_CHAT_REQ = 501,
            MAP_CHAT_RESP = 502,
            MAP_CHAT_PUSH = 550
        }

        /** ErrorCode enum. */
        enum ErrorCode {
            OK = 0,
            UNKNOWN = 1,
            INVALID_PARAM = 2,
            NOT_LOGGED_IN = 3,
            SERVICE_UNAVAILABLE = 4,
            CONFIG_NOT_FOUND = 5,
            LOGIN_INVALID_ACCOUNT = 101,
            LOGIN_TOKEN_INVALID = 102,
            LOGIN_ACCOUNT_BLOCKED = 103,
            LOGIN_ALREADY_ONLINE = 104,
            LOGIN_NEED_CREATE_ROLE = 105,
            ROLE_ALREADY_EXISTS = 106,
            ROLE_NICKNAME_INVALID = 107,
            HERO_NOT_FOUND = 201,
            HERO_ATTR_POINTS_NOT_ENOUGH = 202,
            HERO_TALENT_NOT_FOUND = 203,
            HERO_TALENT_ALREADY_LEARNED = 204,
            HERO_TALENT_POINTS_NOT_ENOUGH = 205,
            MAP_NOT_FOUND = 301,
            MAP_NOT_IN_MAP = 302,
            MAP_PORTAL_TOO_FAR = 303,
            MAP_PRIVATE_FULL = 304,
            MAP_SPAWN_NOT_ALLOWED = 305,
            GAS_ABILITY_NOT_LEARNED = 351,
            GAS_ABILITY_DISABLED = 352,
            GAS_ABILITY_IN_COOLDOWN = 353,
            GAS_ABILITY_COST_NOT_ENOUGH = 354,
            GAS_CASTER_DEAD = 355,
            GAS_CASTER_STUNNED = 356,
            GAS_CASTER_SILENCED = 357,
            GAS_CASTER_ROOTED = 358,
            GAS_TARGET_OUT_OF_RANGE = 359,
            GAS_SAFE_ZONE_FORBIDDEN = 360,
            GAS_RESPAWN_NOT_READY = 361,
            CHAT_CONTENT_INVALID = 401
        }

        /** Properties of a ClientMsg. */
        interface IClientMsg {

            /** ClientMsg msgId */
            msgId?: (number|null);

            /** ClientMsg seq */
            seq?: (number|null);

            /** ClientMsg body */
            body?: (Uint8Array|null);
        }

        /** Represents a ClientMsg. */
        class ClientMsg implements IClientMsg {

            /**
             * Constructs a new ClientMsg.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IClientMsg);

            /** ClientMsg msgId. */
            public msgId: number;

            /** ClientMsg seq. */
            public seq: number;

            /** ClientMsg body. */
            public body: Uint8Array;

            /**
             * Creates a new ClientMsg instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ClientMsg instance
             */
            public static create(properties?: simplegoactor.client.IClientMsg): simplegoactor.client.ClientMsg;

            /**
             * Encodes the specified ClientMsg message. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @param message ClientMsg message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IClientMsg, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ClientMsg message, length delimited. Does not implicitly {@link simplegoactor.client.ClientMsg.verify|verify} messages.
             * @param message ClientMsg message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IClientMsg, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ClientMsg message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ClientMsg;

            /**
             * Decodes a ClientMsg message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ClientMsg
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ClientMsg;

            /**
             * Verifies a ClientMsg message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ClientMsg message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ClientMsg
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ClientMsg;

            /**
             * Creates a plain object from a ClientMsg message. Also converts values to other types if specified.
             * @param message ClientMsg
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ClientMsg, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ClientMsg to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ClientMsg
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** LoginType enum. */
        enum LoginType {
            LOGIN_TYPE_NONE = 0,
            LOGIN_TYPE_DEBUG = 1,
            LOGIN_TYPE_WX = 2
        }

        /** Properties of a PlayerBrief. */
        interface IPlayerBrief {

            /** PlayerBrief playerId */
            playerId?: (number|Long|null);

            /** PlayerBrief loginType */
            loginType?: (simplegoactor.client.LoginType|null);

            /** PlayerBrief loginName */
            loginName?: (string|null);

            /** PlayerBrief nickname */
            nickname?: (string|null);

            /** PlayerBrief heroId */
            heroId?: (number|null);

            /** PlayerBrief level */
            level?: (number|null);

            /** PlayerBrief exp */
            exp?: (number|Long|null);

            /** PlayerBrief freeAttrPoints */
            freeAttrPoints?: (number|null);

            /** PlayerBrief freeTalentPoints */
            freeTalentPoints?: (number|null);

            /** PlayerBrief currentMapId */
            currentMapId?: (number|null);

            /** PlayerBrief currentMapKey */
            currentMapKey?: (string|null);

            /** PlayerBrief pvpKills */
            pvpKills?: (number|null);

            /** PlayerBrief pvpDeaths */
            pvpDeaths?: (number|null);

            /** PlayerBrief monsterKills */
            monsterKills?: (number|null);

            /** PlayerBrief clientIp */
            clientIp?: (string|null);
        }

        /** Represents a PlayerBrief. */
        class PlayerBrief implements IPlayerBrief {

            /**
             * Constructs a new PlayerBrief.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerBrief);

            /** PlayerBrief playerId. */
            public playerId: (number|Long);

            /** PlayerBrief loginType. */
            public loginType: simplegoactor.client.LoginType;

            /** PlayerBrief loginName. */
            public loginName: string;

            /** PlayerBrief nickname. */
            public nickname: string;

            /** PlayerBrief heroId. */
            public heroId: number;

            /** PlayerBrief level. */
            public level: number;

            /** PlayerBrief exp. */
            public exp: (number|Long);

            /** PlayerBrief freeAttrPoints. */
            public freeAttrPoints: number;

            /** PlayerBrief freeTalentPoints. */
            public freeTalentPoints: number;

            /** PlayerBrief currentMapId. */
            public currentMapId: number;

            /** PlayerBrief currentMapKey. */
            public currentMapKey: string;

            /** PlayerBrief pvpKills. */
            public pvpKills: number;

            /** PlayerBrief pvpDeaths. */
            public pvpDeaths: number;

            /** PlayerBrief monsterKills. */
            public monsterKills: number;

            /** PlayerBrief clientIp. */
            public clientIp: string;

            /**
             * Creates a new PlayerBrief instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerBrief instance
             */
            public static create(properties?: simplegoactor.client.IPlayerBrief): simplegoactor.client.PlayerBrief;

            /**
             * Encodes the specified PlayerBrief message. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @param message PlayerBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerBrief message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerBrief.verify|verify} messages.
             * @param message PlayerBrief message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerBrief, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerBrief;

            /**
             * Decodes a PlayerBrief message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerBrief
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerBrief;

            /**
             * Verifies a PlayerBrief message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerBrief message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerBrief
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerBrief;

            /**
             * Creates a plain object from a PlayerBrief message. Also converts values to other types if specified.
             * @param message PlayerBrief
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerBrief, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerBrief to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerBrief
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllocatedAttrs. */
        interface IAllocatedAttrs {

            /** AllocatedAttrs strength */
            strength?: (number|null);

            /** AllocatedAttrs intelligence */
            intelligence?: (number|null);

            /** AllocatedAttrs agility */
            agility?: (number|null);

            /** AllocatedAttrs vitality */
            vitality?: (number|null);
        }

        /** Represents an AllocatedAttrs. */
        class AllocatedAttrs implements IAllocatedAttrs {

            /**
             * Constructs a new AllocatedAttrs.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllocatedAttrs);

            /** AllocatedAttrs strength. */
            public strength: number;

            /** AllocatedAttrs intelligence. */
            public intelligence: number;

            /** AllocatedAttrs agility. */
            public agility: number;

            /** AllocatedAttrs vitality. */
            public vitality: number;

            /**
             * Creates a new AllocatedAttrs instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllocatedAttrs instance
             */
            public static create(properties?: simplegoactor.client.IAllocatedAttrs): simplegoactor.client.AllocatedAttrs;

            /**
             * Encodes the specified AllocatedAttrs message. Does not implicitly {@link simplegoactor.client.AllocatedAttrs.verify|verify} messages.
             * @param message AllocatedAttrs message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllocatedAttrs, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllocatedAttrs message, length delimited. Does not implicitly {@link simplegoactor.client.AllocatedAttrs.verify|verify} messages.
             * @param message AllocatedAttrs message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllocatedAttrs, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllocatedAttrs message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllocatedAttrs
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllocatedAttrs;

            /**
             * Decodes an AllocatedAttrs message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllocatedAttrs
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllocatedAttrs;

            /**
             * Verifies an AllocatedAttrs message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllocatedAttrs message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllocatedAttrs
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllocatedAttrs;

            /**
             * Creates a plain object from an AllocatedAttrs message. Also converts values to other types if specified.
             * @param message AllocatedAttrs
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllocatedAttrs, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllocatedAttrs to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllocatedAttrs
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a HeartReq. */
        interface IHeartReq {

            /** HeartReq clientTime */
            clientTime?: (number|Long|null);
        }

        /** Represents a HeartReq. */
        class HeartReq implements IHeartReq {

            /**
             * Constructs a new HeartReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IHeartReq);

            /** HeartReq clientTime. */
            public clientTime: (number|Long);

            /**
             * Creates a new HeartReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns HeartReq instance
             */
            public static create(properties?: simplegoactor.client.IHeartReq): simplegoactor.client.HeartReq;

            /**
             * Encodes the specified HeartReq message. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @param message HeartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IHeartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified HeartReq message, length delimited. Does not implicitly {@link simplegoactor.client.HeartReq.verify|verify} messages.
             * @param message HeartReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IHeartReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a HeartReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.HeartReq;

            /**
             * Decodes a HeartReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns HeartReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.HeartReq;

            /**
             * Verifies a HeartReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a HeartReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns HeartReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.HeartReq;

            /**
             * Creates a plain object from a HeartReq message. Also converts values to other types if specified.
             * @param message HeartReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.HeartReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this HeartReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for HeartReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a HeartResp. */
        interface IHeartResp {

            /** HeartResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** HeartResp serverTime */
            serverTime?: (number|Long|null);
        }

        /** Represents a HeartResp. */
        class HeartResp implements IHeartResp {

            /**
             * Constructs a new HeartResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IHeartResp);

            /** HeartResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** HeartResp serverTime. */
            public serverTime: (number|Long);

            /**
             * Creates a new HeartResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns HeartResp instance
             */
            public static create(properties?: simplegoactor.client.IHeartResp): simplegoactor.client.HeartResp;

            /**
             * Encodes the specified HeartResp message. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @param message HeartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IHeartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified HeartResp message, length delimited. Does not implicitly {@link simplegoactor.client.HeartResp.verify|verify} messages.
             * @param message HeartResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IHeartResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a HeartResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.HeartResp;

            /**
             * Decodes a HeartResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns HeartResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.HeartResp;

            /**
             * Verifies a HeartResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a HeartResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns HeartResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.HeartResp;

            /**
             * Creates a plain object from a HeartResp message. Also converts values to other types if specified.
             * @param message HeartResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.HeartResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this HeartResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for HeartResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerLoginReq. */
        interface IPlayerLoginReq {

            /** PlayerLoginReq loginType */
            loginType?: (simplegoactor.client.LoginType|null);

            /** PlayerLoginReq loginName */
            loginName?: (string|null);

            /** PlayerLoginReq token */
            token?: (string|null);
        }

        /** Represents a PlayerLoginReq. */
        class PlayerLoginReq implements IPlayerLoginReq {

            /**
             * Constructs a new PlayerLoginReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginReq);

            /** PlayerLoginReq loginType. */
            public loginType: simplegoactor.client.LoginType;

            /** PlayerLoginReq loginName. */
            public loginName: string;

            /** PlayerLoginReq token. */
            public token: string;

            /**
             * Creates a new PlayerLoginReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerLoginReq instance
             */
            public static create(properties?: simplegoactor.client.IPlayerLoginReq): simplegoactor.client.PlayerLoginReq;

            /**
             * Encodes the specified PlayerLoginReq message. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @param message PlayerLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerLoginReq message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginReq.verify|verify} messages.
             * @param message PlayerLoginReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerLoginReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerLoginReq;

            /**
             * Decodes a PlayerLoginReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerLoginReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerLoginReq;

            /**
             * Verifies a PlayerLoginReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerLoginReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerLoginReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerLoginReq;

            /**
             * Creates a plain object from a PlayerLoginReq message. Also converts values to other types if specified.
             * @param message PlayerLoginReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerLoginReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerLoginReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerLoginReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerLoginResp. */
        interface IPlayerLoginResp {

            /** PlayerLoginResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** PlayerLoginResp needCreateRole */
            needCreateRole?: (boolean|null);

            /** PlayerLoginResp brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerLoginResp serverTimeMs */
            serverTimeMs?: (number|Long|null);
        }

        /** Represents a PlayerLoginResp. */
        class PlayerLoginResp implements IPlayerLoginResp {

            /**
             * Constructs a new PlayerLoginResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerLoginResp);

            /** PlayerLoginResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** PlayerLoginResp needCreateRole. */
            public needCreateRole: boolean;

            /** PlayerLoginResp brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerLoginResp serverTimeMs. */
            public serverTimeMs: (number|Long);

            /**
             * Creates a new PlayerLoginResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerLoginResp instance
             */
            public static create(properties?: simplegoactor.client.IPlayerLoginResp): simplegoactor.client.PlayerLoginResp;

            /**
             * Encodes the specified PlayerLoginResp message. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @param message PlayerLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerLoginResp message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerLoginResp.verify|verify} messages.
             * @param message PlayerLoginResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerLoginResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerLoginResp;

            /**
             * Decodes a PlayerLoginResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerLoginResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerLoginResp;

            /**
             * Verifies a PlayerLoginResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerLoginResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerLoginResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerLoginResp;

            /**
             * Creates a plain object from a PlayerLoginResp message. Also converts values to other types if specified.
             * @param message PlayerLoginResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerLoginResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerLoginResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerLoginResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a CreateRoleReq. */
        interface ICreateRoleReq {

            /** CreateRoleReq nickname */
            nickname?: (string|null);

            /** CreateRoleReq heroId */
            heroId?: (number|null);
        }

        /** Represents a CreateRoleReq. */
        class CreateRoleReq implements ICreateRoleReq {

            /**
             * Constructs a new CreateRoleReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ICreateRoleReq);

            /** CreateRoleReq nickname. */
            public nickname: string;

            /** CreateRoleReq heroId. */
            public heroId: number;

            /**
             * Creates a new CreateRoleReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns CreateRoleReq instance
             */
            public static create(properties?: simplegoactor.client.ICreateRoleReq): simplegoactor.client.CreateRoleReq;

            /**
             * Encodes the specified CreateRoleReq message. Does not implicitly {@link simplegoactor.client.CreateRoleReq.verify|verify} messages.
             * @param message CreateRoleReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ICreateRoleReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified CreateRoleReq message, length delimited. Does not implicitly {@link simplegoactor.client.CreateRoleReq.verify|verify} messages.
             * @param message CreateRoleReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ICreateRoleReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a CreateRoleReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns CreateRoleReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.CreateRoleReq;

            /**
             * Decodes a CreateRoleReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns CreateRoleReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.CreateRoleReq;

            /**
             * Verifies a CreateRoleReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a CreateRoleReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns CreateRoleReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.CreateRoleReq;

            /**
             * Creates a plain object from a CreateRoleReq message. Also converts values to other types if specified.
             * @param message CreateRoleReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.CreateRoleReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this CreateRoleReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for CreateRoleReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a CreateRoleResp. */
        interface ICreateRoleResp {

            /** CreateRoleResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** CreateRoleResp brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);
        }

        /** Represents a CreateRoleResp. */
        class CreateRoleResp implements ICreateRoleResp {

            /**
             * Constructs a new CreateRoleResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ICreateRoleResp);

            /** CreateRoleResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** CreateRoleResp brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /**
             * Creates a new CreateRoleResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns CreateRoleResp instance
             */
            public static create(properties?: simplegoactor.client.ICreateRoleResp): simplegoactor.client.CreateRoleResp;

            /**
             * Encodes the specified CreateRoleResp message. Does not implicitly {@link simplegoactor.client.CreateRoleResp.verify|verify} messages.
             * @param message CreateRoleResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ICreateRoleResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified CreateRoleResp message, length delimited. Does not implicitly {@link simplegoactor.client.CreateRoleResp.verify|verify} messages.
             * @param message CreateRoleResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ICreateRoleResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a CreateRoleResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns CreateRoleResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.CreateRoleResp;

            /**
             * Decodes a CreateRoleResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns CreateRoleResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.CreateRoleResp;

            /**
             * Verifies a CreateRoleResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a CreateRoleResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns CreateRoleResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.CreateRoleResp;

            /**
             * Creates a plain object from a CreateRoleResp message. Also converts values to other types if specified.
             * @param message CreateRoleResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.CreateRoleResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this CreateRoleResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for CreateRoleResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a PlayerInfoPush. */
        interface IPlayerInfoPush {

            /** PlayerInfoPush brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerInfoPush serverTimeMs */
            serverTimeMs?: (number|Long|null);
        }

        /** Represents a PlayerInfoPush. */
        class PlayerInfoPush implements IPlayerInfoPush {

            /**
             * Constructs a new PlayerInfoPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IPlayerInfoPush);

            /** PlayerInfoPush brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** PlayerInfoPush serverTimeMs. */
            public serverTimeMs: (number|Long);

            /**
             * Creates a new PlayerInfoPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns PlayerInfoPush instance
             */
            public static create(properties?: simplegoactor.client.IPlayerInfoPush): simplegoactor.client.PlayerInfoPush;

            /**
             * Encodes the specified PlayerInfoPush message. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @param message PlayerInfoPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IPlayerInfoPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified PlayerInfoPush message, length delimited. Does not implicitly {@link simplegoactor.client.PlayerInfoPush.verify|verify} messages.
             * @param message PlayerInfoPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IPlayerInfoPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.PlayerInfoPush;

            /**
             * Decodes a PlayerInfoPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns PlayerInfoPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.PlayerInfoPush;

            /**
             * Verifies a PlayerInfoPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a PlayerInfoPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns PlayerInfoPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.PlayerInfoPush;

            /**
             * Creates a plain object from a PlayerInfoPush message. Also converts values to other types if specified.
             * @param message PlayerInfoPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.PlayerInfoPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this PlayerInfoPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for PlayerInfoPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AccountKickedPush. */
        interface IAccountKickedPush {

            /** AccountKickedPush reason */
            reason?: (simplegoactor.client.LogoutReason|null);

            /** AccountKickedPush message */
            message?: (string|null);
        }

        /** Represents an AccountKickedPush. */
        class AccountKickedPush implements IAccountKickedPush {

            /**
             * Constructs a new AccountKickedPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAccountKickedPush);

            /** AccountKickedPush reason. */
            public reason: simplegoactor.client.LogoutReason;

            /** AccountKickedPush message. */
            public message: string;

            /**
             * Creates a new AccountKickedPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AccountKickedPush instance
             */
            public static create(properties?: simplegoactor.client.IAccountKickedPush): simplegoactor.client.AccountKickedPush;

            /**
             * Encodes the specified AccountKickedPush message. Does not implicitly {@link simplegoactor.client.AccountKickedPush.verify|verify} messages.
             * @param message AccountKickedPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAccountKickedPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AccountKickedPush message, length delimited. Does not implicitly {@link simplegoactor.client.AccountKickedPush.verify|verify} messages.
             * @param message AccountKickedPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAccountKickedPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AccountKickedPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AccountKickedPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AccountKickedPush;

            /**
             * Decodes an AccountKickedPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AccountKickedPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AccountKickedPush;

            /**
             * Verifies an AccountKickedPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AccountKickedPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AccountKickedPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AccountKickedPush;

            /**
             * Creates a plain object from an AccountKickedPush message. Also converts values to other types if specified.
             * @param message AccountKickedPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AccountKickedPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AccountKickedPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AccountKickedPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ClockSyncPush. */
        interface IClockSyncPush {

            /** ClockSyncPush serverTimeMs */
            serverTimeMs?: (number|Long|null);

            /** ClockSyncPush offsetMs */
            offsetMs?: (number|Long|null);
        }

        /** Represents a ClockSyncPush. */
        class ClockSyncPush implements IClockSyncPush {

            /**
             * Constructs a new ClockSyncPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IClockSyncPush);

            /** ClockSyncPush serverTimeMs. */
            public serverTimeMs: (number|Long);

            /** ClockSyncPush offsetMs. */
            public offsetMs: (number|Long);

            /**
             * Creates a new ClockSyncPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ClockSyncPush instance
             */
            public static create(properties?: simplegoactor.client.IClockSyncPush): simplegoactor.client.ClockSyncPush;

            /**
             * Encodes the specified ClockSyncPush message. Does not implicitly {@link simplegoactor.client.ClockSyncPush.verify|verify} messages.
             * @param message ClockSyncPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IClockSyncPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ClockSyncPush message, length delimited. Does not implicitly {@link simplegoactor.client.ClockSyncPush.verify|verify} messages.
             * @param message ClockSyncPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IClockSyncPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ClockSyncPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ClockSyncPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ClockSyncPush;

            /**
             * Decodes a ClockSyncPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ClockSyncPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ClockSyncPush;

            /**
             * Verifies a ClockSyncPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ClockSyncPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ClockSyncPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ClockSyncPush;

            /**
             * Creates a plain object from a ClockSyncPush message. Also converts values to other types if specified.
             * @param message ClockSyncPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ClockSyncPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ClockSyncPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ClockSyncPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** LogoutReason enum. */
        enum LogoutReason {
            LOGOUT_REASON_NONE = 0,
            LOGOUT_OTHER_LOGIN = 1,
            LOGOUT_SERVER_SHUTDOWN = 2,
            LOGOUT_HEARTBEAT_TIMEOUT = 3,
            LOGOUT_ADMIN_KICK = 4
        }

        /** Properties of a GetHeroProfileReq. */
        interface IGetHeroProfileReq {
        }

        /** Represents a GetHeroProfileReq. */
        class GetHeroProfileReq implements IGetHeroProfileReq {

            /**
             * Constructs a new GetHeroProfileReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGetHeroProfileReq);

            /**
             * Creates a new GetHeroProfileReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GetHeroProfileReq instance
             */
            public static create(properties?: simplegoactor.client.IGetHeroProfileReq): simplegoactor.client.GetHeroProfileReq;

            /**
             * Encodes the specified GetHeroProfileReq message. Does not implicitly {@link simplegoactor.client.GetHeroProfileReq.verify|verify} messages.
             * @param message GetHeroProfileReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGetHeroProfileReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GetHeroProfileReq message, length delimited. Does not implicitly {@link simplegoactor.client.GetHeroProfileReq.verify|verify} messages.
             * @param message GetHeroProfileReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGetHeroProfileReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GetHeroProfileReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GetHeroProfileReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GetHeroProfileReq;

            /**
             * Decodes a GetHeroProfileReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GetHeroProfileReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GetHeroProfileReq;

            /**
             * Verifies a GetHeroProfileReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GetHeroProfileReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GetHeroProfileReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GetHeroProfileReq;

            /**
             * Creates a plain object from a GetHeroProfileReq message. Also converts values to other types if specified.
             * @param message GetHeroProfileReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GetHeroProfileReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GetHeroProfileReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GetHeroProfileReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GetHeroProfileResp. */
        interface IGetHeroProfileResp {

            /** GetHeroProfileResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** GetHeroProfileResp brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** GetHeroProfileResp allocatedAttrs */
            allocatedAttrs?: (simplegoactor.client.IAllocatedAttrs|null);

            /** GetHeroProfileResp learnedTalents */
            learnedTalents?: (number[]|null);

            /** GetHeroProfileResp activeAbilities */
            activeAbilities?: (number[]|null);
        }

        /** Represents a GetHeroProfileResp. */
        class GetHeroProfileResp implements IGetHeroProfileResp {

            /**
             * Constructs a new GetHeroProfileResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGetHeroProfileResp);

            /** GetHeroProfileResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** GetHeroProfileResp brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** GetHeroProfileResp allocatedAttrs. */
            public allocatedAttrs?: (simplegoactor.client.IAllocatedAttrs|null);

            /** GetHeroProfileResp learnedTalents. */
            public learnedTalents: number[];

            /** GetHeroProfileResp activeAbilities. */
            public activeAbilities: number[];

            /**
             * Creates a new GetHeroProfileResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GetHeroProfileResp instance
             */
            public static create(properties?: simplegoactor.client.IGetHeroProfileResp): simplegoactor.client.GetHeroProfileResp;

            /**
             * Encodes the specified GetHeroProfileResp message. Does not implicitly {@link simplegoactor.client.GetHeroProfileResp.verify|verify} messages.
             * @param message GetHeroProfileResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGetHeroProfileResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GetHeroProfileResp message, length delimited. Does not implicitly {@link simplegoactor.client.GetHeroProfileResp.verify|verify} messages.
             * @param message GetHeroProfileResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGetHeroProfileResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GetHeroProfileResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GetHeroProfileResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GetHeroProfileResp;

            /**
             * Decodes a GetHeroProfileResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GetHeroProfileResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GetHeroProfileResp;

            /**
             * Verifies a GetHeroProfileResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GetHeroProfileResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GetHeroProfileResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GetHeroProfileResp;

            /**
             * Creates a plain object from a GetHeroProfileResp message. Also converts values to other types if specified.
             * @param message GetHeroProfileResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GetHeroProfileResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GetHeroProfileResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GetHeroProfileResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SwitchHeroReq. */
        interface ISwitchHeroReq {

            /** SwitchHeroReq heroId */
            heroId?: (number|null);
        }

        /** Represents a SwitchHeroReq. */
        class SwitchHeroReq implements ISwitchHeroReq {

            /**
             * Constructs a new SwitchHeroReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISwitchHeroReq);

            /** SwitchHeroReq heroId. */
            public heroId: number;

            /**
             * Creates a new SwitchHeroReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SwitchHeroReq instance
             */
            public static create(properties?: simplegoactor.client.ISwitchHeroReq): simplegoactor.client.SwitchHeroReq;

            /**
             * Encodes the specified SwitchHeroReq message. Does not implicitly {@link simplegoactor.client.SwitchHeroReq.verify|verify} messages.
             * @param message SwitchHeroReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISwitchHeroReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SwitchHeroReq message, length delimited. Does not implicitly {@link simplegoactor.client.SwitchHeroReq.verify|verify} messages.
             * @param message SwitchHeroReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISwitchHeroReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SwitchHeroReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SwitchHeroReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SwitchHeroReq;

            /**
             * Decodes a SwitchHeroReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SwitchHeroReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SwitchHeroReq;

            /**
             * Verifies a SwitchHeroReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SwitchHeroReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SwitchHeroReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SwitchHeroReq;

            /**
             * Creates a plain object from a SwitchHeroReq message. Also converts values to other types if specified.
             * @param message SwitchHeroReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SwitchHeroReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SwitchHeroReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SwitchHeroReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a SwitchHeroResp. */
        interface ISwitchHeroResp {

            /** SwitchHeroResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** SwitchHeroResp brief */
            brief?: (simplegoactor.client.IPlayerBrief|null);

            /** SwitchHeroResp learnedTalents */
            learnedTalents?: (number[]|null);

            /** SwitchHeroResp activeAbilities */
            activeAbilities?: (number[]|null);
        }

        /** Represents a SwitchHeroResp. */
        class SwitchHeroResp implements ISwitchHeroResp {

            /**
             * Constructs a new SwitchHeroResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ISwitchHeroResp);

            /** SwitchHeroResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** SwitchHeroResp brief. */
            public brief?: (simplegoactor.client.IPlayerBrief|null);

            /** SwitchHeroResp learnedTalents. */
            public learnedTalents: number[];

            /** SwitchHeroResp activeAbilities. */
            public activeAbilities: number[];

            /**
             * Creates a new SwitchHeroResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns SwitchHeroResp instance
             */
            public static create(properties?: simplegoactor.client.ISwitchHeroResp): simplegoactor.client.SwitchHeroResp;

            /**
             * Encodes the specified SwitchHeroResp message. Does not implicitly {@link simplegoactor.client.SwitchHeroResp.verify|verify} messages.
             * @param message SwitchHeroResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ISwitchHeroResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified SwitchHeroResp message, length delimited. Does not implicitly {@link simplegoactor.client.SwitchHeroResp.verify|verify} messages.
             * @param message SwitchHeroResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ISwitchHeroResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a SwitchHeroResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns SwitchHeroResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.SwitchHeroResp;

            /**
             * Decodes a SwitchHeroResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns SwitchHeroResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.SwitchHeroResp;

            /**
             * Verifies a SwitchHeroResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a SwitchHeroResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns SwitchHeroResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.SwitchHeroResp;

            /**
             * Creates a plain object from a SwitchHeroResp message. Also converts values to other types if specified.
             * @param message SwitchHeroResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.SwitchHeroResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this SwitchHeroResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for SwitchHeroResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllocateAttrReq. */
        interface IAllocateAttrReq {

            /** AllocateAttrReq attrId */
            attrId?: (string|null);

            /** AllocateAttrReq points */
            points?: (number|null);
        }

        /** Represents an AllocateAttrReq. */
        class AllocateAttrReq implements IAllocateAttrReq {

            /**
             * Constructs a new AllocateAttrReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllocateAttrReq);

            /** AllocateAttrReq attrId. */
            public attrId: string;

            /** AllocateAttrReq points. */
            public points: number;

            /**
             * Creates a new AllocateAttrReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllocateAttrReq instance
             */
            public static create(properties?: simplegoactor.client.IAllocateAttrReq): simplegoactor.client.AllocateAttrReq;

            /**
             * Encodes the specified AllocateAttrReq message. Does not implicitly {@link simplegoactor.client.AllocateAttrReq.verify|verify} messages.
             * @param message AllocateAttrReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllocateAttrReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllocateAttrReq message, length delimited. Does not implicitly {@link simplegoactor.client.AllocateAttrReq.verify|verify} messages.
             * @param message AllocateAttrReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllocateAttrReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllocateAttrReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllocateAttrReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllocateAttrReq;

            /**
             * Decodes an AllocateAttrReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllocateAttrReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllocateAttrReq;

            /**
             * Verifies an AllocateAttrReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllocateAttrReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllocateAttrReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllocateAttrReq;

            /**
             * Creates a plain object from an AllocateAttrReq message. Also converts values to other types if specified.
             * @param message AllocateAttrReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllocateAttrReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllocateAttrReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllocateAttrReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AllocateAttrResp. */
        interface IAllocateAttrResp {

            /** AllocateAttrResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** AllocateAttrResp freeAttrPoints */
            freeAttrPoints?: (number|null);

            /** AllocateAttrResp allocatedAttrs */
            allocatedAttrs?: (simplegoactor.client.IAllocatedAttrs|null);
        }

        /** Represents an AllocateAttrResp. */
        class AllocateAttrResp implements IAllocateAttrResp {

            /**
             * Constructs a new AllocateAttrResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAllocateAttrResp);

            /** AllocateAttrResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** AllocateAttrResp freeAttrPoints. */
            public freeAttrPoints: number;

            /** AllocateAttrResp allocatedAttrs. */
            public allocatedAttrs?: (simplegoactor.client.IAllocatedAttrs|null);

            /**
             * Creates a new AllocateAttrResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AllocateAttrResp instance
             */
            public static create(properties?: simplegoactor.client.IAllocateAttrResp): simplegoactor.client.AllocateAttrResp;

            /**
             * Encodes the specified AllocateAttrResp message. Does not implicitly {@link simplegoactor.client.AllocateAttrResp.verify|verify} messages.
             * @param message AllocateAttrResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAllocateAttrResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AllocateAttrResp message, length delimited. Does not implicitly {@link simplegoactor.client.AllocateAttrResp.verify|verify} messages.
             * @param message AllocateAttrResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAllocateAttrResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AllocateAttrResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AllocateAttrResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AllocateAttrResp;

            /**
             * Decodes an AllocateAttrResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AllocateAttrResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AllocateAttrResp;

            /**
             * Verifies an AllocateAttrResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AllocateAttrResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AllocateAttrResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AllocateAttrResp;

            /**
             * Creates a plain object from an AllocateAttrResp message. Also converts values to other types if specified.
             * @param message AllocateAttrResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AllocateAttrResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AllocateAttrResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AllocateAttrResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a LearnTalentReq. */
        interface ILearnTalentReq {

            /** LearnTalentReq talentId */
            talentId?: (number|null);
        }

        /** Represents a LearnTalentReq. */
        class LearnTalentReq implements ILearnTalentReq {

            /**
             * Constructs a new LearnTalentReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ILearnTalentReq);

            /** LearnTalentReq talentId. */
            public talentId: number;

            /**
             * Creates a new LearnTalentReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns LearnTalentReq instance
             */
            public static create(properties?: simplegoactor.client.ILearnTalentReq): simplegoactor.client.LearnTalentReq;

            /**
             * Encodes the specified LearnTalentReq message. Does not implicitly {@link simplegoactor.client.LearnTalentReq.verify|verify} messages.
             * @param message LearnTalentReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ILearnTalentReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified LearnTalentReq message, length delimited. Does not implicitly {@link simplegoactor.client.LearnTalentReq.verify|verify} messages.
             * @param message LearnTalentReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ILearnTalentReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a LearnTalentReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns LearnTalentReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.LearnTalentReq;

            /**
             * Decodes a LearnTalentReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns LearnTalentReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.LearnTalentReq;

            /**
             * Verifies a LearnTalentReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a LearnTalentReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns LearnTalentReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.LearnTalentReq;

            /**
             * Creates a plain object from a LearnTalentReq message. Also converts values to other types if specified.
             * @param message LearnTalentReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.LearnTalentReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this LearnTalentReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for LearnTalentReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a LearnTalentResp. */
        interface ILearnTalentResp {

            /** LearnTalentResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** LearnTalentResp freeTalentPoints */
            freeTalentPoints?: (number|null);

            /** LearnTalentResp learnedTalents */
            learnedTalents?: (number[]|null);

            /** LearnTalentResp activeAbilities */
            activeAbilities?: (number[]|null);
        }

        /** Represents a LearnTalentResp. */
        class LearnTalentResp implements ILearnTalentResp {

            /**
             * Constructs a new LearnTalentResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ILearnTalentResp);

            /** LearnTalentResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** LearnTalentResp freeTalentPoints. */
            public freeTalentPoints: number;

            /** LearnTalentResp learnedTalents. */
            public learnedTalents: number[];

            /** LearnTalentResp activeAbilities. */
            public activeAbilities: number[];

            /**
             * Creates a new LearnTalentResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns LearnTalentResp instance
             */
            public static create(properties?: simplegoactor.client.ILearnTalentResp): simplegoactor.client.LearnTalentResp;

            /**
             * Encodes the specified LearnTalentResp message. Does not implicitly {@link simplegoactor.client.LearnTalentResp.verify|verify} messages.
             * @param message LearnTalentResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ILearnTalentResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified LearnTalentResp message, length delimited. Does not implicitly {@link simplegoactor.client.LearnTalentResp.verify|verify} messages.
             * @param message LearnTalentResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ILearnTalentResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a LearnTalentResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns LearnTalentResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.LearnTalentResp;

            /**
             * Decodes a LearnTalentResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns LearnTalentResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.LearnTalentResp;

            /**
             * Verifies a LearnTalentResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a LearnTalentResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns LearnTalentResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.LearnTalentResp;

            /**
             * Creates a plain object from a LearnTalentResp message. Also converts values to other types if specified.
             * @param message LearnTalentResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.LearnTalentResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this LearnTalentResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for LearnTalentResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ResetTalentReq. */
        interface IResetTalentReq {
        }

        /** Represents a ResetTalentReq. */
        class ResetTalentReq implements IResetTalentReq {

            /**
             * Constructs a new ResetTalentReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IResetTalentReq);

            /**
             * Creates a new ResetTalentReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ResetTalentReq instance
             */
            public static create(properties?: simplegoactor.client.IResetTalentReq): simplegoactor.client.ResetTalentReq;

            /**
             * Encodes the specified ResetTalentReq message. Does not implicitly {@link simplegoactor.client.ResetTalentReq.verify|verify} messages.
             * @param message ResetTalentReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IResetTalentReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ResetTalentReq message, length delimited. Does not implicitly {@link simplegoactor.client.ResetTalentReq.verify|verify} messages.
             * @param message ResetTalentReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IResetTalentReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ResetTalentReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ResetTalentReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ResetTalentReq;

            /**
             * Decodes a ResetTalentReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ResetTalentReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ResetTalentReq;

            /**
             * Verifies a ResetTalentReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ResetTalentReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ResetTalentReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ResetTalentReq;

            /**
             * Creates a plain object from a ResetTalentReq message. Also converts values to other types if specified.
             * @param message ResetTalentReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ResetTalentReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ResetTalentReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ResetTalentReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a ResetTalentResp. */
        interface IResetTalentResp {

            /** ResetTalentResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** ResetTalentResp freeTalentPoints */
            freeTalentPoints?: (number|null);

            /** ResetTalentResp learnedTalents */
            learnedTalents?: (number[]|null);

            /** ResetTalentResp activeAbilities */
            activeAbilities?: (number[]|null);
        }

        /** Represents a ResetTalentResp. */
        class ResetTalentResp implements IResetTalentResp {

            /**
             * Constructs a new ResetTalentResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IResetTalentResp);

            /** ResetTalentResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** ResetTalentResp freeTalentPoints. */
            public freeTalentPoints: number;

            /** ResetTalentResp learnedTalents. */
            public learnedTalents: number[];

            /** ResetTalentResp activeAbilities. */
            public activeAbilities: number[];

            /**
             * Creates a new ResetTalentResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns ResetTalentResp instance
             */
            public static create(properties?: simplegoactor.client.IResetTalentResp): simplegoactor.client.ResetTalentResp;

            /**
             * Encodes the specified ResetTalentResp message. Does not implicitly {@link simplegoactor.client.ResetTalentResp.verify|verify} messages.
             * @param message ResetTalentResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IResetTalentResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified ResetTalentResp message, length delimited. Does not implicitly {@link simplegoactor.client.ResetTalentResp.verify|verify} messages.
             * @param message ResetTalentResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IResetTalentResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a ResetTalentResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns ResetTalentResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.ResetTalentResp;

            /**
             * Decodes a ResetTalentResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns ResetTalentResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.ResetTalentResp;

            /**
             * Verifies a ResetTalentResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a ResetTalentResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns ResetTalentResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.ResetTalentResp;

            /**
             * Creates a plain object from a ResetTalentResp message. Also converts values to other types if specified.
             * @param message ResetTalentResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.ResetTalentResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this ResetTalentResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for ResetTalentResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapEnterReq. */
        interface IMapEnterReq {
        }

        /** Represents a MapEnterReq. */
        class MapEnterReq implements IMapEnterReq {

            /**
             * Constructs a new MapEnterReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapEnterReq);

            /**
             * Creates a new MapEnterReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapEnterReq instance
             */
            public static create(properties?: simplegoactor.client.IMapEnterReq): simplegoactor.client.MapEnterReq;

            /**
             * Encodes the specified MapEnterReq message. Does not implicitly {@link simplegoactor.client.MapEnterReq.verify|verify} messages.
             * @param message MapEnterReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapEnterReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapEnterReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapEnterReq.verify|verify} messages.
             * @param message MapEnterReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapEnterReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapEnterReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapEnterReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapEnterReq;

            /**
             * Decodes a MapEnterReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapEnterReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapEnterReq;

            /**
             * Verifies a MapEnterReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapEnterReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapEnterReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapEnterReq;

            /**
             * Creates a plain object from a MapEnterReq message. Also converts values to other types if specified.
             * @param message MapEnterReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapEnterReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapEnterReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapEnterReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapEnterResp. */
        interface IMapEnterResp {

            /** MapEnterResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapEnterResp mapId */
            mapId?: (number|null);

            /** MapEnterResp mapKey */
            mapKey?: (string|null);

            /** MapEnterResp mapName */
            mapName?: (string|null);

            /** MapEnterResp isPrivate */
            isPrivate?: (boolean|null);

            /** MapEnterResp allowPvp */
            allowPvp?: (boolean|null);

            /** MapEnterResp meEntityId */
            meEntityId?: (number|null);

            /** MapEnterResp entities */
            entities?: (simplegoactor.client.IMapEntityInfo[]|null);

            /** MapEnterResp projectiles */
            projectiles?: (simplegoactor.client.IMapProjectileInfo[]|null);

            /** MapEnterResp fields */
            fields?: (simplegoactor.client.IMapMagicFieldInfo[]|null);

            /** MapEnterResp abilities */
            abilities?: (simplegoactor.client.IAbilityRuntimeInfo[]|null);

            /** MapEnterResp serverTimeMs */
            serverTimeMs?: (number|Long|null);

            /** MapEnterResp isCross */
            isCross?: (boolean|null);

            /** MapEnterResp nodeName */
            nodeName?: (string|null);
        }

        /** Represents a MapEnterResp. */
        class MapEnterResp implements IMapEnterResp {

            /**
             * Constructs a new MapEnterResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapEnterResp);

            /** MapEnterResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapEnterResp mapId. */
            public mapId: number;

            /** MapEnterResp mapKey. */
            public mapKey: string;

            /** MapEnterResp mapName. */
            public mapName: string;

            /** MapEnterResp isPrivate. */
            public isPrivate: boolean;

            /** MapEnterResp allowPvp. */
            public allowPvp: boolean;

            /** MapEnterResp meEntityId. */
            public meEntityId: number;

            /** MapEnterResp entities. */
            public entities: simplegoactor.client.IMapEntityInfo[];

            /** MapEnterResp projectiles. */
            public projectiles: simplegoactor.client.IMapProjectileInfo[];

            /** MapEnterResp fields. */
            public fields: simplegoactor.client.IMapMagicFieldInfo[];

            /** MapEnterResp abilities. */
            public abilities: simplegoactor.client.IAbilityRuntimeInfo[];

            /** MapEnterResp serverTimeMs. */
            public serverTimeMs: (number|Long);

            /** MapEnterResp isCross. */
            public isCross: boolean;

            /** MapEnterResp nodeName. */
            public nodeName: string;

            /**
             * Creates a new MapEnterResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapEnterResp instance
             */
            public static create(properties?: simplegoactor.client.IMapEnterResp): simplegoactor.client.MapEnterResp;

            /**
             * Encodes the specified MapEnterResp message. Does not implicitly {@link simplegoactor.client.MapEnterResp.verify|verify} messages.
             * @param message MapEnterResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapEnterResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapEnterResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapEnterResp.verify|verify} messages.
             * @param message MapEnterResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapEnterResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapEnterResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapEnterResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapEnterResp;

            /**
             * Decodes a MapEnterResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapEnterResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapEnterResp;

            /**
             * Verifies a MapEnterResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapEnterResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapEnterResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapEnterResp;

            /**
             * Creates a plain object from a MapEnterResp message. Also converts values to other types if specified.
             * @param message MapEnterResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapEnterResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapEnterResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapEnterResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapChangeMapReq. */
        interface IMapChangeMapReq {

            /** MapChangeMapReq targetMapId */
            targetMapId?: (number|null);

            /** MapChangeMapReq portalId */
            portalId?: (number|null);
        }

        /** Represents a MapChangeMapReq. */
        class MapChangeMapReq implements IMapChangeMapReq {

            /**
             * Constructs a new MapChangeMapReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapChangeMapReq);

            /** MapChangeMapReq targetMapId. */
            public targetMapId: number;

            /** MapChangeMapReq portalId. */
            public portalId: number;

            /**
             * Creates a new MapChangeMapReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapChangeMapReq instance
             */
            public static create(properties?: simplegoactor.client.IMapChangeMapReq): simplegoactor.client.MapChangeMapReq;

            /**
             * Encodes the specified MapChangeMapReq message. Does not implicitly {@link simplegoactor.client.MapChangeMapReq.verify|verify} messages.
             * @param message MapChangeMapReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapChangeMapReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapChangeMapReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapChangeMapReq.verify|verify} messages.
             * @param message MapChangeMapReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapChangeMapReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapChangeMapReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapChangeMapReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapChangeMapReq;

            /**
             * Decodes a MapChangeMapReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapChangeMapReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapChangeMapReq;

            /**
             * Verifies a MapChangeMapReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapChangeMapReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapChangeMapReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapChangeMapReq;

            /**
             * Creates a plain object from a MapChangeMapReq message. Also converts values to other types if specified.
             * @param message MapChangeMapReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapChangeMapReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapChangeMapReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapChangeMapReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapChangeMapResp. */
        interface IMapChangeMapResp {

            /** MapChangeMapResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapChangeMapResp mapId */
            mapId?: (number|null);

            /** MapChangeMapResp mapKey */
            mapKey?: (string|null);

            /** MapChangeMapResp isCross */
            isCross?: (boolean|null);

            /** MapChangeMapResp needTransfer */
            needTransfer?: (boolean|null);

            /** MapChangeMapResp targetWsUrl */
            targetWsUrl?: (string|null);

            /** MapChangeMapResp transferToken */
            transferToken?: (string|null);
        }

        /** Represents a MapChangeMapResp. */
        class MapChangeMapResp implements IMapChangeMapResp {

            /**
             * Constructs a new MapChangeMapResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapChangeMapResp);

            /** MapChangeMapResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapChangeMapResp mapId. */
            public mapId: number;

            /** MapChangeMapResp mapKey. */
            public mapKey: string;

            /** MapChangeMapResp isCross. */
            public isCross: boolean;

            /** MapChangeMapResp needTransfer. */
            public needTransfer: boolean;

            /** MapChangeMapResp targetWsUrl. */
            public targetWsUrl: string;

            /** MapChangeMapResp transferToken. */
            public transferToken: string;

            /**
             * Creates a new MapChangeMapResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapChangeMapResp instance
             */
            public static create(properties?: simplegoactor.client.IMapChangeMapResp): simplegoactor.client.MapChangeMapResp;

            /**
             * Encodes the specified MapChangeMapResp message. Does not implicitly {@link simplegoactor.client.MapChangeMapResp.verify|verify} messages.
             * @param message MapChangeMapResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapChangeMapResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapChangeMapResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapChangeMapResp.verify|verify} messages.
             * @param message MapChangeMapResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapChangeMapResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapChangeMapResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapChangeMapResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapChangeMapResp;

            /**
             * Decodes a MapChangeMapResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapChangeMapResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapChangeMapResp;

            /**
             * Verifies a MapChangeMapResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapChangeMapResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapChangeMapResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapChangeMapResp;

            /**
             * Creates a plain object from a MapChangeMapResp message. Also converts values to other types if specified.
             * @param message MapChangeMapResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapChangeMapResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapChangeMapResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapChangeMapResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCreatePrivateReq. */
        interface IMapCreatePrivateReq {

            /** MapCreatePrivateReq title */
            title?: (string|null);
        }

        /** Represents a MapCreatePrivateReq. */
        class MapCreatePrivateReq implements IMapCreatePrivateReq {

            /**
             * Constructs a new MapCreatePrivateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCreatePrivateReq);

            /** MapCreatePrivateReq title. */
            public title: string;

            /**
             * Creates a new MapCreatePrivateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCreatePrivateReq instance
             */
            public static create(properties?: simplegoactor.client.IMapCreatePrivateReq): simplegoactor.client.MapCreatePrivateReq;

            /**
             * Encodes the specified MapCreatePrivateReq message. Does not implicitly {@link simplegoactor.client.MapCreatePrivateReq.verify|verify} messages.
             * @param message MapCreatePrivateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCreatePrivateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCreatePrivateReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapCreatePrivateReq.verify|verify} messages.
             * @param message MapCreatePrivateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCreatePrivateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCreatePrivateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCreatePrivateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCreatePrivateReq;

            /**
             * Decodes a MapCreatePrivateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCreatePrivateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCreatePrivateReq;

            /**
             * Verifies a MapCreatePrivateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCreatePrivateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCreatePrivateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCreatePrivateReq;

            /**
             * Creates a plain object from a MapCreatePrivateReq message. Also converts values to other types if specified.
             * @param message MapCreatePrivateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCreatePrivateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCreatePrivateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCreatePrivateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCreatePrivateResp. */
        interface IMapCreatePrivateResp {

            /** MapCreatePrivateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapCreatePrivateResp roomCode */
            roomCode?: (string|null);

            /** MapCreatePrivateResp mapId */
            mapId?: (number|null);
        }

        /** Represents a MapCreatePrivateResp. */
        class MapCreatePrivateResp implements IMapCreatePrivateResp {

            /**
             * Constructs a new MapCreatePrivateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCreatePrivateResp);

            /** MapCreatePrivateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapCreatePrivateResp roomCode. */
            public roomCode: string;

            /** MapCreatePrivateResp mapId. */
            public mapId: number;

            /**
             * Creates a new MapCreatePrivateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCreatePrivateResp instance
             */
            public static create(properties?: simplegoactor.client.IMapCreatePrivateResp): simplegoactor.client.MapCreatePrivateResp;

            /**
             * Encodes the specified MapCreatePrivateResp message. Does not implicitly {@link simplegoactor.client.MapCreatePrivateResp.verify|verify} messages.
             * @param message MapCreatePrivateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCreatePrivateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCreatePrivateResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapCreatePrivateResp.verify|verify} messages.
             * @param message MapCreatePrivateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCreatePrivateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCreatePrivateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCreatePrivateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCreatePrivateResp;

            /**
             * Decodes a MapCreatePrivateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCreatePrivateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCreatePrivateResp;

            /**
             * Verifies a MapCreatePrivateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCreatePrivateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCreatePrivateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCreatePrivateResp;

            /**
             * Creates a plain object from a MapCreatePrivateResp message. Also converts values to other types if specified.
             * @param message MapCreatePrivateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCreatePrivateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCreatePrivateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCreatePrivateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapJoinPrivateReq. */
        interface IMapJoinPrivateReq {

            /** MapJoinPrivateReq roomCode */
            roomCode?: (string|null);
        }

        /** Represents a MapJoinPrivateReq. */
        class MapJoinPrivateReq implements IMapJoinPrivateReq {

            /**
             * Constructs a new MapJoinPrivateReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapJoinPrivateReq);

            /** MapJoinPrivateReq roomCode. */
            public roomCode: string;

            /**
             * Creates a new MapJoinPrivateReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapJoinPrivateReq instance
             */
            public static create(properties?: simplegoactor.client.IMapJoinPrivateReq): simplegoactor.client.MapJoinPrivateReq;

            /**
             * Encodes the specified MapJoinPrivateReq message. Does not implicitly {@link simplegoactor.client.MapJoinPrivateReq.verify|verify} messages.
             * @param message MapJoinPrivateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapJoinPrivateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapJoinPrivateReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapJoinPrivateReq.verify|verify} messages.
             * @param message MapJoinPrivateReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapJoinPrivateReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapJoinPrivateReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapJoinPrivateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapJoinPrivateReq;

            /**
             * Decodes a MapJoinPrivateReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapJoinPrivateReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapJoinPrivateReq;

            /**
             * Verifies a MapJoinPrivateReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapJoinPrivateReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapJoinPrivateReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapJoinPrivateReq;

            /**
             * Creates a plain object from a MapJoinPrivateReq message. Also converts values to other types if specified.
             * @param message MapJoinPrivateReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapJoinPrivateReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapJoinPrivateReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapJoinPrivateReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapJoinPrivateResp. */
        interface IMapJoinPrivateResp {

            /** MapJoinPrivateResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapJoinPrivateResp roomCode */
            roomCode?: (string|null);

            /** MapJoinPrivateResp mapId */
            mapId?: (number|null);
        }

        /** Represents a MapJoinPrivateResp. */
        class MapJoinPrivateResp implements IMapJoinPrivateResp {

            /**
             * Constructs a new MapJoinPrivateResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapJoinPrivateResp);

            /** MapJoinPrivateResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapJoinPrivateResp roomCode. */
            public roomCode: string;

            /** MapJoinPrivateResp mapId. */
            public mapId: number;

            /**
             * Creates a new MapJoinPrivateResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapJoinPrivateResp instance
             */
            public static create(properties?: simplegoactor.client.IMapJoinPrivateResp): simplegoactor.client.MapJoinPrivateResp;

            /**
             * Encodes the specified MapJoinPrivateResp message. Does not implicitly {@link simplegoactor.client.MapJoinPrivateResp.verify|verify} messages.
             * @param message MapJoinPrivateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapJoinPrivateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapJoinPrivateResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapJoinPrivateResp.verify|verify} messages.
             * @param message MapJoinPrivateResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapJoinPrivateResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapJoinPrivateResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapJoinPrivateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapJoinPrivateResp;

            /**
             * Decodes a MapJoinPrivateResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapJoinPrivateResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapJoinPrivateResp;

            /**
             * Verifies a MapJoinPrivateResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapJoinPrivateResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapJoinPrivateResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapJoinPrivateResp;

            /**
             * Creates a plain object from a MapJoinPrivateResp message. Also converts values to other types if specified.
             * @param message MapJoinPrivateResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapJoinPrivateResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapJoinPrivateResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapJoinPrivateResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapListReq. */
        interface IMapListReq {
        }

        /** Represents a MapListReq. */
        class MapListReq implements IMapListReq {

            /**
             * Constructs a new MapListReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapListReq);

            /**
             * Creates a new MapListReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapListReq instance
             */
            public static create(properties?: simplegoactor.client.IMapListReq): simplegoactor.client.MapListReq;

            /**
             * Encodes the specified MapListReq message. Does not implicitly {@link simplegoactor.client.MapListReq.verify|verify} messages.
             * @param message MapListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapListReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapListReq.verify|verify} messages.
             * @param message MapListReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapListReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapListReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapListReq;

            /**
             * Decodes a MapListReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapListReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapListReq;

            /**
             * Verifies a MapListReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapListReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapListReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapListReq;

            /**
             * Creates a plain object from a MapListReq message. Also converts values to other types if specified.
             * @param message MapListReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapListReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapListReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapListReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapListResp. */
        interface IMapListResp {

            /** MapListResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapListResp maps */
            maps?: (simplegoactor.client.IMapSummary[]|null);
        }

        /** Represents a MapListResp. */
        class MapListResp implements IMapListResp {

            /**
             * Constructs a new MapListResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapListResp);

            /** MapListResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapListResp maps. */
            public maps: simplegoactor.client.IMapSummary[];

            /**
             * Creates a new MapListResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapListResp instance
             */
            public static create(properties?: simplegoactor.client.IMapListResp): simplegoactor.client.MapListResp;

            /**
             * Encodes the specified MapListResp message. Does not implicitly {@link simplegoactor.client.MapListResp.verify|verify} messages.
             * @param message MapListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapListResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapListResp.verify|verify} messages.
             * @param message MapListResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapListResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapListResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapListResp;

            /**
             * Decodes a MapListResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapListResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapListResp;

            /**
             * Verifies a MapListResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapListResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapListResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapListResp;

            /**
             * Creates a plain object from a MapListResp message. Also converts values to other types if specified.
             * @param message MapListResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapListResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapListResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapListResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapMoveReq. */
        interface IMapMoveReq {

            /** MapMoveReq x */
            x?: (number|null);

            /** MapMoveReq y */
            y?: (number|null);

            /** MapMoveReq dirX */
            dirX?: (number|null);

            /** MapMoveReq dirY */
            dirY?: (number|null);

            /** MapMoveReq facing */
            facing?: (number|null);
        }

        /** Represents a MapMoveReq. */
        class MapMoveReq implements IMapMoveReq {

            /**
             * Constructs a new MapMoveReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapMoveReq);

            /** MapMoveReq x. */
            public x: number;

            /** MapMoveReq y. */
            public y: number;

            /** MapMoveReq dirX. */
            public dirX: number;

            /** MapMoveReq dirY. */
            public dirY: number;

            /** MapMoveReq facing. */
            public facing: number;

            /**
             * Creates a new MapMoveReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapMoveReq instance
             */
            public static create(properties?: simplegoactor.client.IMapMoveReq): simplegoactor.client.MapMoveReq;

            /**
             * Encodes the specified MapMoveReq message. Does not implicitly {@link simplegoactor.client.MapMoveReq.verify|verify} messages.
             * @param message MapMoveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapMoveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapMoveReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapMoveReq.verify|verify} messages.
             * @param message MapMoveReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapMoveReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapMoveReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapMoveReq;

            /**
             * Decodes a MapMoveReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapMoveReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapMoveReq;

            /**
             * Verifies a MapMoveReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapMoveReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapMoveReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapMoveReq;

            /**
             * Creates a plain object from a MapMoveReq message. Also converts values to other types if specified.
             * @param message MapMoveReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapMoveReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapMoveReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapMoveReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapMoveResp. */
        interface IMapMoveResp {

            /** MapMoveResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapMoveResp x */
            x?: (number|null);

            /** MapMoveResp y */
            y?: (number|null);
        }

        /** Represents a MapMoveResp. */
        class MapMoveResp implements IMapMoveResp {

            /**
             * Constructs a new MapMoveResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapMoveResp);

            /** MapMoveResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapMoveResp x. */
            public x: number;

            /** MapMoveResp y. */
            public y: number;

            /**
             * Creates a new MapMoveResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapMoveResp instance
             */
            public static create(properties?: simplegoactor.client.IMapMoveResp): simplegoactor.client.MapMoveResp;

            /**
             * Encodes the specified MapMoveResp message. Does not implicitly {@link simplegoactor.client.MapMoveResp.verify|verify} messages.
             * @param message MapMoveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapMoveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapMoveResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapMoveResp.verify|verify} messages.
             * @param message MapMoveResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapMoveResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapMoveResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapMoveResp;

            /**
             * Decodes a MapMoveResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapMoveResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapMoveResp;

            /**
             * Verifies a MapMoveResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapMoveResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapMoveResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapMoveResp;

            /**
             * Creates a plain object from a MapMoveResp message. Also converts values to other types if specified.
             * @param message MapMoveResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapMoveResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapMoveResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapMoveResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCastAbilityReq. */
        interface IMapCastAbilityReq {

            /** MapCastAbilityReq abilityId */
            abilityId?: (number|null);

            /** MapCastAbilityReq targetEntityId */
            targetEntityId?: (number|null);

            /** MapCastAbilityReq aimX */
            aimX?: (number|null);

            /** MapCastAbilityReq aimY */
            aimY?: (number|null);

            /** MapCastAbilityReq dirX */
            dirX?: (number|null);

            /** MapCastAbilityReq dirY */
            dirY?: (number|null);
        }

        /** Represents a MapCastAbilityReq. */
        class MapCastAbilityReq implements IMapCastAbilityReq {

            /**
             * Constructs a new MapCastAbilityReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCastAbilityReq);

            /** MapCastAbilityReq abilityId. */
            public abilityId: number;

            /** MapCastAbilityReq targetEntityId. */
            public targetEntityId: number;

            /** MapCastAbilityReq aimX. */
            public aimX: number;

            /** MapCastAbilityReq aimY. */
            public aimY: number;

            /** MapCastAbilityReq dirX. */
            public dirX: number;

            /** MapCastAbilityReq dirY. */
            public dirY: number;

            /**
             * Creates a new MapCastAbilityReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCastAbilityReq instance
             */
            public static create(properties?: simplegoactor.client.IMapCastAbilityReq): simplegoactor.client.MapCastAbilityReq;

            /**
             * Encodes the specified MapCastAbilityReq message. Does not implicitly {@link simplegoactor.client.MapCastAbilityReq.verify|verify} messages.
             * @param message MapCastAbilityReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCastAbilityReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCastAbilityReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapCastAbilityReq.verify|verify} messages.
             * @param message MapCastAbilityReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCastAbilityReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCastAbilityReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCastAbilityReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCastAbilityReq;

            /**
             * Decodes a MapCastAbilityReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCastAbilityReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCastAbilityReq;

            /**
             * Verifies a MapCastAbilityReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCastAbilityReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCastAbilityReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCastAbilityReq;

            /**
             * Creates a plain object from a MapCastAbilityReq message. Also converts values to other types if specified.
             * @param message MapCastAbilityReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCastAbilityReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCastAbilityReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCastAbilityReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCastAbilityResp. */
        interface IMapCastAbilityResp {

            /** MapCastAbilityResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapCastAbilityResp runtime */
            runtime?: (simplegoactor.client.IAbilityRuntimeInfo|null);
        }

        /** Represents a MapCastAbilityResp. */
        class MapCastAbilityResp implements IMapCastAbilityResp {

            /**
             * Constructs a new MapCastAbilityResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCastAbilityResp);

            /** MapCastAbilityResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapCastAbilityResp runtime. */
            public runtime?: (simplegoactor.client.IAbilityRuntimeInfo|null);

            /**
             * Creates a new MapCastAbilityResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCastAbilityResp instance
             */
            public static create(properties?: simplegoactor.client.IMapCastAbilityResp): simplegoactor.client.MapCastAbilityResp;

            /**
             * Encodes the specified MapCastAbilityResp message. Does not implicitly {@link simplegoactor.client.MapCastAbilityResp.verify|verify} messages.
             * @param message MapCastAbilityResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCastAbilityResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCastAbilityResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapCastAbilityResp.verify|verify} messages.
             * @param message MapCastAbilityResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCastAbilityResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCastAbilityResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCastAbilityResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCastAbilityResp;

            /**
             * Decodes a MapCastAbilityResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCastAbilityResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCastAbilityResp;

            /**
             * Verifies a MapCastAbilityResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCastAbilityResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCastAbilityResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCastAbilityResp;

            /**
             * Creates a plain object from a MapCastAbilityResp message. Also converts values to other types if specified.
             * @param message MapCastAbilityResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCastAbilityResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCastAbilityResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCastAbilityResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCancelAbilityReq. */
        interface IMapCancelAbilityReq {
        }

        /** Represents a MapCancelAbilityReq. */
        class MapCancelAbilityReq implements IMapCancelAbilityReq {

            /**
             * Constructs a new MapCancelAbilityReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCancelAbilityReq);

            /**
             * Creates a new MapCancelAbilityReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCancelAbilityReq instance
             */
            public static create(properties?: simplegoactor.client.IMapCancelAbilityReq): simplegoactor.client.MapCancelAbilityReq;

            /**
             * Encodes the specified MapCancelAbilityReq message. Does not implicitly {@link simplegoactor.client.MapCancelAbilityReq.verify|verify} messages.
             * @param message MapCancelAbilityReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCancelAbilityReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCancelAbilityReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapCancelAbilityReq.verify|verify} messages.
             * @param message MapCancelAbilityReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCancelAbilityReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCancelAbilityReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCancelAbilityReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCancelAbilityReq;

            /**
             * Decodes a MapCancelAbilityReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCancelAbilityReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCancelAbilityReq;

            /**
             * Verifies a MapCancelAbilityReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCancelAbilityReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCancelAbilityReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCancelAbilityReq;

            /**
             * Creates a plain object from a MapCancelAbilityReq message. Also converts values to other types if specified.
             * @param message MapCancelAbilityReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCancelAbilityReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCancelAbilityReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCancelAbilityReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCancelAbilityResp. */
        interface IMapCancelAbilityResp {

            /** MapCancelAbilityResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a MapCancelAbilityResp. */
        class MapCancelAbilityResp implements IMapCancelAbilityResp {

            /**
             * Constructs a new MapCancelAbilityResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCancelAbilityResp);

            /** MapCancelAbilityResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new MapCancelAbilityResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCancelAbilityResp instance
             */
            public static create(properties?: simplegoactor.client.IMapCancelAbilityResp): simplegoactor.client.MapCancelAbilityResp;

            /**
             * Encodes the specified MapCancelAbilityResp message. Does not implicitly {@link simplegoactor.client.MapCancelAbilityResp.verify|verify} messages.
             * @param message MapCancelAbilityResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCancelAbilityResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCancelAbilityResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapCancelAbilityResp.verify|verify} messages.
             * @param message MapCancelAbilityResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCancelAbilityResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCancelAbilityResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCancelAbilityResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCancelAbilityResp;

            /**
             * Decodes a MapCancelAbilityResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCancelAbilityResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCancelAbilityResp;

            /**
             * Verifies a MapCancelAbilityResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCancelAbilityResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCancelAbilityResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCancelAbilityResp;

            /**
             * Creates a plain object from a MapCancelAbilityResp message. Also converts values to other types if specified.
             * @param message MapCancelAbilityResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCancelAbilityResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCancelAbilityResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCancelAbilityResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapRespawnReq. */
        interface IMapRespawnReq {

            /** MapRespawnReq backToCity */
            backToCity?: (boolean|null);
        }

        /** Represents a MapRespawnReq. */
        class MapRespawnReq implements IMapRespawnReq {

            /**
             * Constructs a new MapRespawnReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapRespawnReq);

            /** MapRespawnReq backToCity. */
            public backToCity: boolean;

            /**
             * Creates a new MapRespawnReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapRespawnReq instance
             */
            public static create(properties?: simplegoactor.client.IMapRespawnReq): simplegoactor.client.MapRespawnReq;

            /**
             * Encodes the specified MapRespawnReq message. Does not implicitly {@link simplegoactor.client.MapRespawnReq.verify|verify} messages.
             * @param message MapRespawnReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapRespawnReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapRespawnReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapRespawnReq.verify|verify} messages.
             * @param message MapRespawnReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapRespawnReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapRespawnReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapRespawnReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapRespawnReq;

            /**
             * Decodes a MapRespawnReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapRespawnReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapRespawnReq;

            /**
             * Verifies a MapRespawnReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapRespawnReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapRespawnReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapRespawnReq;

            /**
             * Creates a plain object from a MapRespawnReq message. Also converts values to other types if specified.
             * @param message MapRespawnReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapRespawnReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapRespawnReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapRespawnReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapRespawnResp. */
        interface IMapRespawnResp {

            /** MapRespawnResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapRespawnResp mapId */
            mapId?: (number|null);

            /** MapRespawnResp x */
            x?: (number|null);

            /** MapRespawnResp y */
            y?: (number|null);

            /** MapRespawnResp hp */
            hp?: (number|null);

            /** MapRespawnResp mp */
            mp?: (number|null);
        }

        /** Represents a MapRespawnResp. */
        class MapRespawnResp implements IMapRespawnResp {

            /**
             * Constructs a new MapRespawnResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapRespawnResp);

            /** MapRespawnResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapRespawnResp mapId. */
            public mapId: number;

            /** MapRespawnResp x. */
            public x: number;

            /** MapRespawnResp y. */
            public y: number;

            /** MapRespawnResp hp. */
            public hp: number;

            /** MapRespawnResp mp. */
            public mp: number;

            /**
             * Creates a new MapRespawnResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapRespawnResp instance
             */
            public static create(properties?: simplegoactor.client.IMapRespawnResp): simplegoactor.client.MapRespawnResp;

            /**
             * Encodes the specified MapRespawnResp message. Does not implicitly {@link simplegoactor.client.MapRespawnResp.verify|verify} messages.
             * @param message MapRespawnResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapRespawnResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapRespawnResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapRespawnResp.verify|verify} messages.
             * @param message MapRespawnResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapRespawnResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapRespawnResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapRespawnResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapRespawnResp;

            /**
             * Decodes a MapRespawnResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapRespawnResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapRespawnResp;

            /**
             * Verifies a MapRespawnResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapRespawnResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapRespawnResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapRespawnResp;

            /**
             * Creates a plain object from a MapRespawnResp message. Also converts values to other types if specified.
             * @param message MapRespawnResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapRespawnResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapRespawnResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapRespawnResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapSpawnUnitReq. */
        interface IMapSpawnUnitReq {

            /** MapSpawnUnitReq action */
            action?: (string|null);

            /** MapSpawnUnitReq configId */
            configId?: (number|null);

            /** MapSpawnUnitReq camp */
            camp?: (number|null);

            /** MapSpawnUnitReq x */
            x?: (number|null);

            /** MapSpawnUnitReq y */
            y?: (number|null);
        }

        /** Represents a MapSpawnUnitReq. */
        class MapSpawnUnitReq implements IMapSpawnUnitReq {

            /**
             * Constructs a new MapSpawnUnitReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapSpawnUnitReq);

            /** MapSpawnUnitReq action. */
            public action: string;

            /** MapSpawnUnitReq configId. */
            public configId: number;

            /** MapSpawnUnitReq camp. */
            public camp: number;

            /** MapSpawnUnitReq x. */
            public x: number;

            /** MapSpawnUnitReq y. */
            public y: number;

            /**
             * Creates a new MapSpawnUnitReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapSpawnUnitReq instance
             */
            public static create(properties?: simplegoactor.client.IMapSpawnUnitReq): simplegoactor.client.MapSpawnUnitReq;

            /**
             * Encodes the specified MapSpawnUnitReq message. Does not implicitly {@link simplegoactor.client.MapSpawnUnitReq.verify|verify} messages.
             * @param message MapSpawnUnitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapSpawnUnitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapSpawnUnitReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapSpawnUnitReq.verify|verify} messages.
             * @param message MapSpawnUnitReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapSpawnUnitReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapSpawnUnitReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapSpawnUnitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapSpawnUnitReq;

            /**
             * Decodes a MapSpawnUnitReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapSpawnUnitReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapSpawnUnitReq;

            /**
             * Verifies a MapSpawnUnitReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapSpawnUnitReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapSpawnUnitReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapSpawnUnitReq;

            /**
             * Creates a plain object from a MapSpawnUnitReq message. Also converts values to other types if specified.
             * @param message MapSpawnUnitReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapSpawnUnitReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapSpawnUnitReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapSpawnUnitReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapSpawnUnitResp. */
        interface IMapSpawnUnitResp {

            /** MapSpawnUnitResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapSpawnUnitResp entityId */
            entityId?: (number|null);

            /** MapSpawnUnitResp affectedCnt */
            affectedCnt?: (number|null);
        }

        /** Represents a MapSpawnUnitResp. */
        class MapSpawnUnitResp implements IMapSpawnUnitResp {

            /**
             * Constructs a new MapSpawnUnitResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapSpawnUnitResp);

            /** MapSpawnUnitResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapSpawnUnitResp entityId. */
            public entityId: number;

            /** MapSpawnUnitResp affectedCnt. */
            public affectedCnt: number;

            /**
             * Creates a new MapSpawnUnitResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapSpawnUnitResp instance
             */
            public static create(properties?: simplegoactor.client.IMapSpawnUnitResp): simplegoactor.client.MapSpawnUnitResp;

            /**
             * Encodes the specified MapSpawnUnitResp message. Does not implicitly {@link simplegoactor.client.MapSpawnUnitResp.verify|verify} messages.
             * @param message MapSpawnUnitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapSpawnUnitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapSpawnUnitResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapSpawnUnitResp.verify|verify} messages.
             * @param message MapSpawnUnitResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapSpawnUnitResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapSpawnUnitResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapSpawnUnitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapSpawnUnitResp;

            /**
             * Decodes a MapSpawnUnitResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapSpawnUnitResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapSpawnUnitResp;

            /**
             * Verifies a MapSpawnUnitResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapSpawnUnitResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapSpawnUnitResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapSpawnUnitResp;

            /**
             * Creates a plain object from a MapSpawnUnitResp message. Also converts values to other types if specified.
             * @param message MapSpawnUnitResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapSpawnUnitResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapSpawnUnitResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapSpawnUnitResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapTogglePvpCampReq. */
        interface IMapTogglePvpCampReq {

            /** MapTogglePvpCampReq camp */
            camp?: (number|null);
        }

        /** Represents a MapTogglePvpCampReq. */
        class MapTogglePvpCampReq implements IMapTogglePvpCampReq {

            /**
             * Constructs a new MapTogglePvpCampReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapTogglePvpCampReq);

            /** MapTogglePvpCampReq camp. */
            public camp: number;

            /**
             * Creates a new MapTogglePvpCampReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapTogglePvpCampReq instance
             */
            public static create(properties?: simplegoactor.client.IMapTogglePvpCampReq): simplegoactor.client.MapTogglePvpCampReq;

            /**
             * Encodes the specified MapTogglePvpCampReq message. Does not implicitly {@link simplegoactor.client.MapTogglePvpCampReq.verify|verify} messages.
             * @param message MapTogglePvpCampReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapTogglePvpCampReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapTogglePvpCampReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapTogglePvpCampReq.verify|verify} messages.
             * @param message MapTogglePvpCampReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapTogglePvpCampReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapTogglePvpCampReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapTogglePvpCampReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapTogglePvpCampReq;

            /**
             * Decodes a MapTogglePvpCampReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapTogglePvpCampReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapTogglePvpCampReq;

            /**
             * Verifies a MapTogglePvpCampReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapTogglePvpCampReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapTogglePvpCampReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapTogglePvpCampReq;

            /**
             * Creates a plain object from a MapTogglePvpCampReq message. Also converts values to other types if specified.
             * @param message MapTogglePvpCampReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapTogglePvpCampReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapTogglePvpCampReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapTogglePvpCampReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapTogglePvpCampResp. */
        interface IMapTogglePvpCampResp {

            /** MapTogglePvpCampResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapTogglePvpCampResp camp */
            camp?: (number|null);
        }

        /** Represents a MapTogglePvpCampResp. */
        class MapTogglePvpCampResp implements IMapTogglePvpCampResp {

            /**
             * Constructs a new MapTogglePvpCampResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapTogglePvpCampResp);

            /** MapTogglePvpCampResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapTogglePvpCampResp camp. */
            public camp: number;

            /**
             * Creates a new MapTogglePvpCampResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapTogglePvpCampResp instance
             */
            public static create(properties?: simplegoactor.client.IMapTogglePvpCampResp): simplegoactor.client.MapTogglePvpCampResp;

            /**
             * Encodes the specified MapTogglePvpCampResp message. Does not implicitly {@link simplegoactor.client.MapTogglePvpCampResp.verify|verify} messages.
             * @param message MapTogglePvpCampResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapTogglePvpCampResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapTogglePvpCampResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapTogglePvpCampResp.verify|verify} messages.
             * @param message MapTogglePvpCampResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapTogglePvpCampResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapTogglePvpCampResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapTogglePvpCampResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapTogglePvpCampResp;

            /**
             * Decodes a MapTogglePvpCampResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapTogglePvpCampResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapTogglePvpCampResp;

            /**
             * Verifies a MapTogglePvpCampResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapTogglePvpCampResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapTogglePvpCampResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapTogglePvpCampResp;

            /**
             * Creates a plain object from a MapTogglePvpCampResp message. Also converts values to other types if specified.
             * @param message MapTogglePvpCampResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapTogglePvpCampResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapTogglePvpCampResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapTogglePvpCampResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapGasDebugSubReq. */
        interface IMapGasDebugSubReq {

            /** MapGasDebugSubReq targetEntityId */
            targetEntityId?: (number|null);
        }

        /** Represents a MapGasDebugSubReq. */
        class MapGasDebugSubReq implements IMapGasDebugSubReq {

            /**
             * Constructs a new MapGasDebugSubReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapGasDebugSubReq);

            /** MapGasDebugSubReq targetEntityId. */
            public targetEntityId: number;

            /**
             * Creates a new MapGasDebugSubReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapGasDebugSubReq instance
             */
            public static create(properties?: simplegoactor.client.IMapGasDebugSubReq): simplegoactor.client.MapGasDebugSubReq;

            /**
             * Encodes the specified MapGasDebugSubReq message. Does not implicitly {@link simplegoactor.client.MapGasDebugSubReq.verify|verify} messages.
             * @param message MapGasDebugSubReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapGasDebugSubReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapGasDebugSubReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapGasDebugSubReq.verify|verify} messages.
             * @param message MapGasDebugSubReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapGasDebugSubReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapGasDebugSubReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapGasDebugSubReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapGasDebugSubReq;

            /**
             * Decodes a MapGasDebugSubReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapGasDebugSubReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapGasDebugSubReq;

            /**
             * Verifies a MapGasDebugSubReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapGasDebugSubReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapGasDebugSubReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapGasDebugSubReq;

            /**
             * Creates a plain object from a MapGasDebugSubReq message. Also converts values to other types if specified.
             * @param message MapGasDebugSubReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapGasDebugSubReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapGasDebugSubReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapGasDebugSubReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapGasDebugSubResp. */
        interface IMapGasDebugSubResp {

            /** MapGasDebugSubResp code */
            code?: (simplegoactor.client.ErrorCode|null);

            /** MapGasDebugSubResp snap */
            snap?: (simplegoactor.client.IGasDebugSnapshot|null);
        }

        /** Represents a MapGasDebugSubResp. */
        class MapGasDebugSubResp implements IMapGasDebugSubResp {

            /**
             * Constructs a new MapGasDebugSubResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapGasDebugSubResp);

            /** MapGasDebugSubResp code. */
            public code: simplegoactor.client.ErrorCode;

            /** MapGasDebugSubResp snap. */
            public snap?: (simplegoactor.client.IGasDebugSnapshot|null);

            /**
             * Creates a new MapGasDebugSubResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapGasDebugSubResp instance
             */
            public static create(properties?: simplegoactor.client.IMapGasDebugSubResp): simplegoactor.client.MapGasDebugSubResp;

            /**
             * Encodes the specified MapGasDebugSubResp message. Does not implicitly {@link simplegoactor.client.MapGasDebugSubResp.verify|verify} messages.
             * @param message MapGasDebugSubResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapGasDebugSubResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapGasDebugSubResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapGasDebugSubResp.verify|verify} messages.
             * @param message MapGasDebugSubResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapGasDebugSubResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapGasDebugSubResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapGasDebugSubResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapGasDebugSubResp;

            /**
             * Decodes a MapGasDebugSubResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapGasDebugSubResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapGasDebugSubResp;

            /**
             * Verifies a MapGasDebugSubResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapGasDebugSubResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapGasDebugSubResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapGasDebugSubResp;

            /**
             * Creates a plain object from a MapGasDebugSubResp message. Also converts values to other types if specified.
             * @param message MapGasDebugSubResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapGasDebugSubResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapGasDebugSubResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapGasDebugSubResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapChatReq. */
        interface IMapChatReq {

            /** MapChatReq content */
            content?: (string|null);
        }

        /** Represents a MapChatReq. */
        class MapChatReq implements IMapChatReq {

            /**
             * Constructs a new MapChatReq.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapChatReq);

            /** MapChatReq content. */
            public content: string;

            /**
             * Creates a new MapChatReq instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapChatReq instance
             */
            public static create(properties?: simplegoactor.client.IMapChatReq): simplegoactor.client.MapChatReq;

            /**
             * Encodes the specified MapChatReq message. Does not implicitly {@link simplegoactor.client.MapChatReq.verify|verify} messages.
             * @param message MapChatReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapChatReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapChatReq message, length delimited. Does not implicitly {@link simplegoactor.client.MapChatReq.verify|verify} messages.
             * @param message MapChatReq message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapChatReq, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapChatReq message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapChatReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapChatReq;

            /**
             * Decodes a MapChatReq message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapChatReq
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapChatReq;

            /**
             * Verifies a MapChatReq message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapChatReq message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapChatReq
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapChatReq;

            /**
             * Creates a plain object from a MapChatReq message. Also converts values to other types if specified.
             * @param message MapChatReq
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapChatReq, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapChatReq to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapChatReq
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapChatResp. */
        interface IMapChatResp {

            /** MapChatResp code */
            code?: (simplegoactor.client.ErrorCode|null);
        }

        /** Represents a MapChatResp. */
        class MapChatResp implements IMapChatResp {

            /**
             * Constructs a new MapChatResp.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapChatResp);

            /** MapChatResp code. */
            public code: simplegoactor.client.ErrorCode;

            /**
             * Creates a new MapChatResp instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapChatResp instance
             */
            public static create(properties?: simplegoactor.client.IMapChatResp): simplegoactor.client.MapChatResp;

            /**
             * Encodes the specified MapChatResp message. Does not implicitly {@link simplegoactor.client.MapChatResp.verify|verify} messages.
             * @param message MapChatResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapChatResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapChatResp message, length delimited. Does not implicitly {@link simplegoactor.client.MapChatResp.verify|verify} messages.
             * @param message MapChatResp message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapChatResp, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapChatResp message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapChatResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapChatResp;

            /**
             * Decodes a MapChatResp message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapChatResp
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapChatResp;

            /**
             * Verifies a MapChatResp message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapChatResp message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapChatResp
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapChatResp;

            /**
             * Creates a plain object from a MapChatResp message. Also converts values to other types if specified.
             * @param message MapChatResp
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapChatResp, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapChatResp to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapChatResp
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapEntityChangePush. */
        interface IMapEntityChangePush {

            /** MapEntityChangePush addOrUpdate */
            addOrUpdate?: (simplegoactor.client.IMapEntityInfo[]|null);

            /** MapEntityChangePush removeEntityIds */
            removeEntityIds?: (number[]|null);
        }

        /** Represents a MapEntityChangePush. */
        class MapEntityChangePush implements IMapEntityChangePush {

            /**
             * Constructs a new MapEntityChangePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapEntityChangePush);

            /** MapEntityChangePush addOrUpdate. */
            public addOrUpdate: simplegoactor.client.IMapEntityInfo[];

            /** MapEntityChangePush removeEntityIds. */
            public removeEntityIds: number[];

            /**
             * Creates a new MapEntityChangePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapEntityChangePush instance
             */
            public static create(properties?: simplegoactor.client.IMapEntityChangePush): simplegoactor.client.MapEntityChangePush;

            /**
             * Encodes the specified MapEntityChangePush message. Does not implicitly {@link simplegoactor.client.MapEntityChangePush.verify|verify} messages.
             * @param message MapEntityChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapEntityChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapEntityChangePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapEntityChangePush.verify|verify} messages.
             * @param message MapEntityChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapEntityChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapEntityChangePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapEntityChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapEntityChangePush;

            /**
             * Decodes a MapEntityChangePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapEntityChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapEntityChangePush;

            /**
             * Verifies a MapEntityChangePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapEntityChangePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapEntityChangePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapEntityChangePush;

            /**
             * Creates a plain object from a MapEntityChangePush message. Also converts values to other types if specified.
             * @param message MapEntityChangePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapEntityChangePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapEntityChangePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapEntityChangePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapMovePush. */
        interface IMapMovePush {

            /** MapMovePush moves */
            moves?: (simplegoactor.client.IEntityMoveState[]|null);
        }

        /** Represents a MapMovePush. */
        class MapMovePush implements IMapMovePush {

            /**
             * Constructs a new MapMovePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapMovePush);

            /** MapMovePush moves. */
            public moves: simplegoactor.client.IEntityMoveState[];

            /**
             * Creates a new MapMovePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapMovePush instance
             */
            public static create(properties?: simplegoactor.client.IMapMovePush): simplegoactor.client.MapMovePush;

            /**
             * Encodes the specified MapMovePush message. Does not implicitly {@link simplegoactor.client.MapMovePush.verify|verify} messages.
             * @param message MapMovePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapMovePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapMovePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapMovePush.verify|verify} messages.
             * @param message MapMovePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapMovePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapMovePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapMovePush;

            /**
             * Decodes a MapMovePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapMovePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapMovePush;

            /**
             * Verifies a MapMovePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapMovePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapMovePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapMovePush;

            /**
             * Creates a plain object from a MapMovePush message. Also converts values to other types if specified.
             * @param message MapMovePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapMovePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapMovePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapMovePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapAbilityStatePush. */
        interface IMapAbilityStatePush {

            /** MapAbilityStatePush abilities */
            abilities?: (simplegoactor.client.IAbilityRuntimeInfo[]|null);
        }

        /** Represents a MapAbilityStatePush. */
        class MapAbilityStatePush implements IMapAbilityStatePush {

            /**
             * Constructs a new MapAbilityStatePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapAbilityStatePush);

            /** MapAbilityStatePush abilities. */
            public abilities: simplegoactor.client.IAbilityRuntimeInfo[];

            /**
             * Creates a new MapAbilityStatePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapAbilityStatePush instance
             */
            public static create(properties?: simplegoactor.client.IMapAbilityStatePush): simplegoactor.client.MapAbilityStatePush;

            /**
             * Encodes the specified MapAbilityStatePush message. Does not implicitly {@link simplegoactor.client.MapAbilityStatePush.verify|verify} messages.
             * @param message MapAbilityStatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapAbilityStatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapAbilityStatePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapAbilityStatePush.verify|verify} messages.
             * @param message MapAbilityStatePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapAbilityStatePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapAbilityStatePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapAbilityStatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapAbilityStatePush;

            /**
             * Decodes a MapAbilityStatePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapAbilityStatePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapAbilityStatePush;

            /**
             * Verifies a MapAbilityStatePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapAbilityStatePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapAbilityStatePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapAbilityStatePush;

            /**
             * Creates a plain object from a MapAbilityStatePush message. Also converts values to other types if specified.
             * @param message MapAbilityStatePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapAbilityStatePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapAbilityStatePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapAbilityStatePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCombatHitPush. */
        interface IMapCombatHitPush {

            /** MapCombatHitPush hits */
            hits?: (simplegoactor.client.ICombatHitEvent[]|null);
        }

        /** Represents a MapCombatHitPush. */
        class MapCombatHitPush implements IMapCombatHitPush {

            /**
             * Constructs a new MapCombatHitPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCombatHitPush);

            /** MapCombatHitPush hits. */
            public hits: simplegoactor.client.ICombatHitEvent[];

            /**
             * Creates a new MapCombatHitPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCombatHitPush instance
             */
            public static create(properties?: simplegoactor.client.IMapCombatHitPush): simplegoactor.client.MapCombatHitPush;

            /**
             * Encodes the specified MapCombatHitPush message. Does not implicitly {@link simplegoactor.client.MapCombatHitPush.verify|verify} messages.
             * @param message MapCombatHitPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCombatHitPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCombatHitPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapCombatHitPush.verify|verify} messages.
             * @param message MapCombatHitPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCombatHitPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCombatHitPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCombatHitPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCombatHitPush;

            /**
             * Decodes a MapCombatHitPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCombatHitPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCombatHitPush;

            /**
             * Verifies a MapCombatHitPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCombatHitPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCombatHitPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCombatHitPush;

            /**
             * Creates a plain object from a MapCombatHitPush message. Also converts values to other types if specified.
             * @param message MapCombatHitPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCombatHitPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCombatHitPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCombatHitPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapCuePush. */
        interface IMapCuePush {

            /** MapCuePush cues */
            cues?: (simplegoactor.client.IGameplayCueEvent[]|null);
        }

        /** Represents a MapCuePush. */
        class MapCuePush implements IMapCuePush {

            /**
             * Constructs a new MapCuePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapCuePush);

            /** MapCuePush cues. */
            public cues: simplegoactor.client.IGameplayCueEvent[];

            /**
             * Creates a new MapCuePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapCuePush instance
             */
            public static create(properties?: simplegoactor.client.IMapCuePush): simplegoactor.client.MapCuePush;

            /**
             * Encodes the specified MapCuePush message. Does not implicitly {@link simplegoactor.client.MapCuePush.verify|verify} messages.
             * @param message MapCuePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapCuePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapCuePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapCuePush.verify|verify} messages.
             * @param message MapCuePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapCuePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapCuePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapCuePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapCuePush;

            /**
             * Decodes a MapCuePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapCuePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapCuePush;

            /**
             * Verifies a MapCuePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapCuePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapCuePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapCuePush;

            /**
             * Creates a plain object from a MapCuePush message. Also converts values to other types if specified.
             * @param message MapCuePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapCuePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapCuePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapCuePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapProjectilePush. */
        interface IMapProjectilePush {

            /** MapProjectilePush spawned */
            spawned?: (simplegoactor.client.IMapProjectileInfo[]|null);

            /** MapProjectilePush updated */
            updated?: (simplegoactor.client.IMapProjectileInfo[]|null);

            /** MapProjectilePush destroyedIds */
            destroyedIds?: (number[]|null);
        }

        /** Represents a MapProjectilePush. */
        class MapProjectilePush implements IMapProjectilePush {

            /**
             * Constructs a new MapProjectilePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapProjectilePush);

            /** MapProjectilePush spawned. */
            public spawned: simplegoactor.client.IMapProjectileInfo[];

            /** MapProjectilePush updated. */
            public updated: simplegoactor.client.IMapProjectileInfo[];

            /** MapProjectilePush destroyedIds. */
            public destroyedIds: number[];

            /**
             * Creates a new MapProjectilePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapProjectilePush instance
             */
            public static create(properties?: simplegoactor.client.IMapProjectilePush): simplegoactor.client.MapProjectilePush;

            /**
             * Encodes the specified MapProjectilePush message. Does not implicitly {@link simplegoactor.client.MapProjectilePush.verify|verify} messages.
             * @param message MapProjectilePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapProjectilePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapProjectilePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapProjectilePush.verify|verify} messages.
             * @param message MapProjectilePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapProjectilePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapProjectilePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapProjectilePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapProjectilePush;

            /**
             * Decodes a MapProjectilePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapProjectilePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapProjectilePush;

            /**
             * Verifies a MapProjectilePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapProjectilePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapProjectilePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapProjectilePush;

            /**
             * Creates a plain object from a MapProjectilePush message. Also converts values to other types if specified.
             * @param message MapProjectilePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapProjectilePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapProjectilePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapProjectilePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapMagicFieldPush. */
        interface IMapMagicFieldPush {

            /** MapMagicFieldPush spawned */
            spawned?: (simplegoactor.client.IMapMagicFieldInfo[]|null);

            /** MapMagicFieldPush triggeredIds */
            triggeredIds?: (number[]|null);

            /** MapMagicFieldPush destroyedIds */
            destroyedIds?: (number[]|null);
        }

        /** Represents a MapMagicFieldPush. */
        class MapMagicFieldPush implements IMapMagicFieldPush {

            /**
             * Constructs a new MapMagicFieldPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapMagicFieldPush);

            /** MapMagicFieldPush spawned. */
            public spawned: simplegoactor.client.IMapMagicFieldInfo[];

            /** MapMagicFieldPush triggeredIds. */
            public triggeredIds: number[];

            /** MapMagicFieldPush destroyedIds. */
            public destroyedIds: number[];

            /**
             * Creates a new MapMagicFieldPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapMagicFieldPush instance
             */
            public static create(properties?: simplegoactor.client.IMapMagicFieldPush): simplegoactor.client.MapMagicFieldPush;

            /**
             * Encodes the specified MapMagicFieldPush message. Does not implicitly {@link simplegoactor.client.MapMagicFieldPush.verify|verify} messages.
             * @param message MapMagicFieldPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapMagicFieldPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapMagicFieldPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapMagicFieldPush.verify|verify} messages.
             * @param message MapMagicFieldPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapMagicFieldPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapMagicFieldPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapMagicFieldPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapMagicFieldPush;

            /**
             * Decodes a MapMagicFieldPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapMagicFieldPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapMagicFieldPush;

            /**
             * Verifies a MapMagicFieldPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapMagicFieldPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapMagicFieldPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapMagicFieldPush;

            /**
             * Creates a plain object from a MapMagicFieldPush message. Also converts values to other types if specified.
             * @param message MapMagicFieldPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapMagicFieldPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapMagicFieldPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapMagicFieldPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapStatusChangePush. */
        interface IMapStatusChangePush {

            /** MapStatusChangePush entityId */
            entityId?: (number|null);

            /** MapStatusChangePush statuses */
            statuses?: (simplegoactor.client.IMapStatusInfo[]|null);
        }

        /** Represents a MapStatusChangePush. */
        class MapStatusChangePush implements IMapStatusChangePush {

            /**
             * Constructs a new MapStatusChangePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapStatusChangePush);

            /** MapStatusChangePush entityId. */
            public entityId: number;

            /** MapStatusChangePush statuses. */
            public statuses: simplegoactor.client.IMapStatusInfo[];

            /**
             * Creates a new MapStatusChangePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapStatusChangePush instance
             */
            public static create(properties?: simplegoactor.client.IMapStatusChangePush): simplegoactor.client.MapStatusChangePush;

            /**
             * Encodes the specified MapStatusChangePush message. Does not implicitly {@link simplegoactor.client.MapStatusChangePush.verify|verify} messages.
             * @param message MapStatusChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapStatusChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapStatusChangePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapStatusChangePush.verify|verify} messages.
             * @param message MapStatusChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapStatusChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapStatusChangePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapStatusChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapStatusChangePush;

            /**
             * Decodes a MapStatusChangePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapStatusChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapStatusChangePush;

            /**
             * Verifies a MapStatusChangePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapStatusChangePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapStatusChangePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapStatusChangePush;

            /**
             * Creates a plain object from a MapStatusChangePush message. Also converts values to other types if specified.
             * @param message MapStatusChangePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapStatusChangePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapStatusChangePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapStatusChangePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapTagChangePush. */
        interface IMapTagChangePush {

            /** MapTagChangePush entityId */
            entityId?: (number|null);

            /** MapTagChangePush tags */
            tags?: (string[]|null);
        }

        /** Represents a MapTagChangePush. */
        class MapTagChangePush implements IMapTagChangePush {

            /**
             * Constructs a new MapTagChangePush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapTagChangePush);

            /** MapTagChangePush entityId. */
            public entityId: number;

            /** MapTagChangePush tags. */
            public tags: string[];

            /**
             * Creates a new MapTagChangePush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapTagChangePush instance
             */
            public static create(properties?: simplegoactor.client.IMapTagChangePush): simplegoactor.client.MapTagChangePush;

            /**
             * Encodes the specified MapTagChangePush message. Does not implicitly {@link simplegoactor.client.MapTagChangePush.verify|verify} messages.
             * @param message MapTagChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapTagChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapTagChangePush message, length delimited. Does not implicitly {@link simplegoactor.client.MapTagChangePush.verify|verify} messages.
             * @param message MapTagChangePush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapTagChangePush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapTagChangePush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapTagChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapTagChangePush;

            /**
             * Decodes a MapTagChangePush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapTagChangePush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapTagChangePush;

            /**
             * Verifies a MapTagChangePush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapTagChangePush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapTagChangePush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapTagChangePush;

            /**
             * Creates a plain object from a MapTagChangePush message. Also converts values to other types if specified.
             * @param message MapTagChangePush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapTagChangePush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapTagChangePush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapTagChangePush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapEntityStatPush. */
        interface IMapEntityStatPush {

            /** MapEntityStatPush deltas */
            deltas?: (simplegoactor.client.IEntityStatDelta[]|null);
        }

        /** Represents a MapEntityStatPush. */
        class MapEntityStatPush implements IMapEntityStatPush {

            /**
             * Constructs a new MapEntityStatPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapEntityStatPush);

            /** MapEntityStatPush deltas. */
            public deltas: simplegoactor.client.IEntityStatDelta[];

            /**
             * Creates a new MapEntityStatPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapEntityStatPush instance
             */
            public static create(properties?: simplegoactor.client.IMapEntityStatPush): simplegoactor.client.MapEntityStatPush;

            /**
             * Encodes the specified MapEntityStatPush message. Does not implicitly {@link simplegoactor.client.MapEntityStatPush.verify|verify} messages.
             * @param message MapEntityStatPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapEntityStatPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapEntityStatPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapEntityStatPush.verify|verify} messages.
             * @param message MapEntityStatPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapEntityStatPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapEntityStatPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapEntityStatPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapEntityStatPush;

            /**
             * Decodes a MapEntityStatPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapEntityStatPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapEntityStatPush;

            /**
             * Verifies a MapEntityStatPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapEntityStatPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapEntityStatPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapEntityStatPush;

            /**
             * Creates a plain object from a MapEntityStatPush message. Also converts values to other types if specified.
             * @param message MapEntityStatPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapEntityStatPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapEntityStatPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapEntityStatPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapSwitchPush. */
        interface IMapSwitchPush {

            /** MapSwitchPush mapId */
            mapId?: (number|null);

            /** MapSwitchPush mapKey */
            mapKey?: (string|null);

            /** MapSwitchPush reason */
            reason?: (string|null);

            /** MapSwitchPush isCross */
            isCross?: (boolean|null);

            /** MapSwitchPush needTransfer */
            needTransfer?: (boolean|null);

            /** MapSwitchPush targetWsUrl */
            targetWsUrl?: (string|null);

            /** MapSwitchPush transferToken */
            transferToken?: (string|null);
        }

        /** Represents a MapSwitchPush. */
        class MapSwitchPush implements IMapSwitchPush {

            /**
             * Constructs a new MapSwitchPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapSwitchPush);

            /** MapSwitchPush mapId. */
            public mapId: number;

            /** MapSwitchPush mapKey. */
            public mapKey: string;

            /** MapSwitchPush reason. */
            public reason: string;

            /** MapSwitchPush isCross. */
            public isCross: boolean;

            /** MapSwitchPush needTransfer. */
            public needTransfer: boolean;

            /** MapSwitchPush targetWsUrl. */
            public targetWsUrl: string;

            /** MapSwitchPush transferToken. */
            public transferToken: string;

            /**
             * Creates a new MapSwitchPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapSwitchPush instance
             */
            public static create(properties?: simplegoactor.client.IMapSwitchPush): simplegoactor.client.MapSwitchPush;

            /**
             * Encodes the specified MapSwitchPush message. Does not implicitly {@link simplegoactor.client.MapSwitchPush.verify|verify} messages.
             * @param message MapSwitchPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapSwitchPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapSwitchPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapSwitchPush.verify|verify} messages.
             * @param message MapSwitchPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapSwitchPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapSwitchPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapSwitchPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapSwitchPush;

            /**
             * Decodes a MapSwitchPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapSwitchPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapSwitchPush;

            /**
             * Verifies a MapSwitchPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapSwitchPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapSwitchPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapSwitchPush;

            /**
             * Creates a plain object from a MapSwitchPush message. Also converts values to other types if specified.
             * @param message MapSwitchPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapSwitchPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapSwitchPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapSwitchPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapGasDebugPush. */
        interface IMapGasDebugPush {

            /** MapGasDebugPush snap */
            snap?: (simplegoactor.client.IGasDebugSnapshot|null);
        }

        /** Represents a MapGasDebugPush. */
        class MapGasDebugPush implements IMapGasDebugPush {

            /**
             * Constructs a new MapGasDebugPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapGasDebugPush);

            /** MapGasDebugPush snap. */
            public snap?: (simplegoactor.client.IGasDebugSnapshot|null);

            /**
             * Creates a new MapGasDebugPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapGasDebugPush instance
             */
            public static create(properties?: simplegoactor.client.IMapGasDebugPush): simplegoactor.client.MapGasDebugPush;

            /**
             * Encodes the specified MapGasDebugPush message. Does not implicitly {@link simplegoactor.client.MapGasDebugPush.verify|verify} messages.
             * @param message MapGasDebugPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapGasDebugPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapGasDebugPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapGasDebugPush.verify|verify} messages.
             * @param message MapGasDebugPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapGasDebugPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapGasDebugPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapGasDebugPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapGasDebugPush;

            /**
             * Decodes a MapGasDebugPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapGasDebugPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapGasDebugPush;

            /**
             * Verifies a MapGasDebugPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapGasDebugPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapGasDebugPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapGasDebugPush;

            /**
             * Creates a plain object from a MapGasDebugPush message. Also converts values to other types if specified.
             * @param message MapGasDebugPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapGasDebugPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapGasDebugPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapGasDebugPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapChatPush. */
        interface IMapChatPush {

            /** MapChatPush senderPlayerId */
            senderPlayerId?: (number|Long|null);

            /** MapChatPush senderName */
            senderName?: (string|null);

            /** MapChatPush senderHeroId */
            senderHeroId?: (number|null);

            /** MapChatPush content */
            content?: (string|null);

            /** MapChatPush sentAtMs */
            sentAtMs?: (number|Long|null);
        }

        /** Represents a MapChatPush. */
        class MapChatPush implements IMapChatPush {

            /**
             * Constructs a new MapChatPush.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapChatPush);

            /** MapChatPush senderPlayerId. */
            public senderPlayerId: (number|Long);

            /** MapChatPush senderName. */
            public senderName: string;

            /** MapChatPush senderHeroId. */
            public senderHeroId: number;

            /** MapChatPush content. */
            public content: string;

            /** MapChatPush sentAtMs. */
            public sentAtMs: (number|Long);

            /**
             * Creates a new MapChatPush instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapChatPush instance
             */
            public static create(properties?: simplegoactor.client.IMapChatPush): simplegoactor.client.MapChatPush;

            /**
             * Encodes the specified MapChatPush message. Does not implicitly {@link simplegoactor.client.MapChatPush.verify|verify} messages.
             * @param message MapChatPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapChatPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapChatPush message, length delimited. Does not implicitly {@link simplegoactor.client.MapChatPush.verify|verify} messages.
             * @param message MapChatPush message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapChatPush, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapChatPush message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapChatPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapChatPush;

            /**
             * Decodes a MapChatPush message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapChatPush
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapChatPush;

            /**
             * Verifies a MapChatPush message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapChatPush message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapChatPush
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapChatPush;

            /**
             * Creates a plain object from a MapChatPush message. Also converts values to other types if specified.
             * @param message MapChatPush
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapChatPush, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapChatPush to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapChatPush
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** MapEntityType enum. */
        enum MapEntityType {
            ENTITY_TYPE_UNKNOWN = 0,
            ENTITY_TYPE_PLAYER = 1,
            ENTITY_TYPE_AI_HERO = 2,
            ENTITY_TYPE_MONSTER = 3
        }

        /** Properties of a MapSummary. */
        interface IMapSummary {

            /** MapSummary mapId */
            mapId?: (number|null);

            /** MapSummary mapKey */
            mapKey?: (string|null);

            /** MapSummary name */
            name?: (string|null);

            /** MapSummary isPrivate */
            isPrivate?: (boolean|null);

            /** MapSummary allowPvp */
            allowPvp?: (boolean|null);

            /** MapSummary playerCount */
            playerCount?: (number|null);

            /** MapSummary aiCount */
            aiCount?: (number|null);

            /** MapSummary monsterCount */
            monsterCount?: (number|null);

            /** MapSummary isCross */
            isCross?: (boolean|null);
        }

        /** Represents a MapSummary. */
        class MapSummary implements IMapSummary {

            /**
             * Constructs a new MapSummary.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapSummary);

            /** MapSummary mapId. */
            public mapId: number;

            /** MapSummary mapKey. */
            public mapKey: string;

            /** MapSummary name. */
            public name: string;

            /** MapSummary isPrivate. */
            public isPrivate: boolean;

            /** MapSummary allowPvp. */
            public allowPvp: boolean;

            /** MapSummary playerCount. */
            public playerCount: number;

            /** MapSummary aiCount. */
            public aiCount: number;

            /** MapSummary monsterCount. */
            public monsterCount: number;

            /** MapSummary isCross. */
            public isCross: boolean;

            /**
             * Creates a new MapSummary instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapSummary instance
             */
            public static create(properties?: simplegoactor.client.IMapSummary): simplegoactor.client.MapSummary;

            /**
             * Encodes the specified MapSummary message. Does not implicitly {@link simplegoactor.client.MapSummary.verify|verify} messages.
             * @param message MapSummary message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapSummary, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapSummary message, length delimited. Does not implicitly {@link simplegoactor.client.MapSummary.verify|verify} messages.
             * @param message MapSummary message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapSummary, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapSummary message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapSummary
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapSummary;

            /**
             * Decodes a MapSummary message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapSummary
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapSummary;

            /**
             * Verifies a MapSummary message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapSummary message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapSummary
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapSummary;

            /**
             * Creates a plain object from a MapSummary message. Also converts values to other types if specified.
             * @param message MapSummary
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapSummary, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapSummary to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapSummary
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapEntityInfo. */
        interface IMapEntityInfo {

            /** MapEntityInfo entityId */
            entityId?: (number|null);

            /** MapEntityInfo entityType */
            entityType?: (simplegoactor.client.MapEntityType|null);

            /** MapEntityInfo playerId */
            playerId?: (number|Long|null);

            /** MapEntityInfo heroId */
            heroId?: (number|null);

            /** MapEntityInfo monsterId */
            monsterId?: (number|null);

            /** MapEntityInfo name */
            name?: (string|null);

            /** MapEntityInfo level */
            level?: (number|null);

            /** MapEntityInfo camp */
            camp?: (number|null);

            /** MapEntityInfo x */
            x?: (number|null);

            /** MapEntityInfo y */
            y?: (number|null);

            /** MapEntityInfo facing */
            facing?: (number|null);

            /** MapEntityInfo hp */
            hp?: (number|null);

            /** MapEntityInfo hpMax */
            hpMax?: (number|null);

            /** MapEntityInfo mp */
            mp?: (number|null);

            /** MapEntityInfo mpMax */
            mpMax?: (number|null);

            /** MapEntityInfo shield */
            shield?: (number|null);

            /** MapEntityInfo shieldMax */
            shieldMax?: (number|null);

            /** MapEntityInfo moveSpeed */
            moveSpeed?: (number|null);

            /** MapEntityInfo alive */
            alive?: (boolean|null);

            /** MapEntityInfo respawnReadyMs */
            respawnReadyMs?: (number|Long|null);

            /** MapEntityInfo tags */
            tags?: (string[]|null);

            /** MapEntityInfo statuses */
            statuses?: (simplegoactor.client.IMapStatusInfo[]|null);

            /** MapEntityInfo isBoss */
            isBoss?: (boolean|null);
        }

        /** Represents a MapEntityInfo. */
        class MapEntityInfo implements IMapEntityInfo {

            /**
             * Constructs a new MapEntityInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapEntityInfo);

            /** MapEntityInfo entityId. */
            public entityId: number;

            /** MapEntityInfo entityType. */
            public entityType: simplegoactor.client.MapEntityType;

            /** MapEntityInfo playerId. */
            public playerId: (number|Long);

            /** MapEntityInfo heroId. */
            public heroId: number;

            /** MapEntityInfo monsterId. */
            public monsterId: number;

            /** MapEntityInfo name. */
            public name: string;

            /** MapEntityInfo level. */
            public level: number;

            /** MapEntityInfo camp. */
            public camp: number;

            /** MapEntityInfo x. */
            public x: number;

            /** MapEntityInfo y. */
            public y: number;

            /** MapEntityInfo facing. */
            public facing: number;

            /** MapEntityInfo hp. */
            public hp: number;

            /** MapEntityInfo hpMax. */
            public hpMax: number;

            /** MapEntityInfo mp. */
            public mp: number;

            /** MapEntityInfo mpMax. */
            public mpMax: number;

            /** MapEntityInfo shield. */
            public shield: number;

            /** MapEntityInfo shieldMax. */
            public shieldMax: number;

            /** MapEntityInfo moveSpeed. */
            public moveSpeed: number;

            /** MapEntityInfo alive. */
            public alive: boolean;

            /** MapEntityInfo respawnReadyMs. */
            public respawnReadyMs: (number|Long);

            /** MapEntityInfo tags. */
            public tags: string[];

            /** MapEntityInfo statuses. */
            public statuses: simplegoactor.client.IMapStatusInfo[];

            /** MapEntityInfo isBoss. */
            public isBoss: boolean;

            /**
             * Creates a new MapEntityInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapEntityInfo instance
             */
            public static create(properties?: simplegoactor.client.IMapEntityInfo): simplegoactor.client.MapEntityInfo;

            /**
             * Encodes the specified MapEntityInfo message. Does not implicitly {@link simplegoactor.client.MapEntityInfo.verify|verify} messages.
             * @param message MapEntityInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapEntityInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapEntityInfo message, length delimited. Does not implicitly {@link simplegoactor.client.MapEntityInfo.verify|verify} messages.
             * @param message MapEntityInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapEntityInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapEntityInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapEntityInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapEntityInfo;

            /**
             * Decodes a MapEntityInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapEntityInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapEntityInfo;

            /**
             * Verifies a MapEntityInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapEntityInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapEntityInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapEntityInfo;

            /**
             * Creates a plain object from a MapEntityInfo message. Also converts values to other types if specified.
             * @param message MapEntityInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapEntityInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapEntityInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapEntityInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an EntityMoveState. */
        interface IEntityMoveState {

            /** EntityMoveState entityId */
            entityId?: (number|null);

            /** EntityMoveState x */
            x?: (number|null);

            /** EntityMoveState y */
            y?: (number|null);

            /** EntityMoveState facing */
            facing?: (number|null);

            /** EntityMoveState moving */
            moving?: (boolean|null);
        }

        /** Represents an EntityMoveState. */
        class EntityMoveState implements IEntityMoveState {

            /**
             * Constructs a new EntityMoveState.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IEntityMoveState);

            /** EntityMoveState entityId. */
            public entityId: number;

            /** EntityMoveState x. */
            public x: number;

            /** EntityMoveState y. */
            public y: number;

            /** EntityMoveState facing. */
            public facing: number;

            /** EntityMoveState moving. */
            public moving: boolean;

            /**
             * Creates a new EntityMoveState instance using the specified properties.
             * @param [properties] Properties to set
             * @returns EntityMoveState instance
             */
            public static create(properties?: simplegoactor.client.IEntityMoveState): simplegoactor.client.EntityMoveState;

            /**
             * Encodes the specified EntityMoveState message. Does not implicitly {@link simplegoactor.client.EntityMoveState.verify|verify} messages.
             * @param message EntityMoveState message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IEntityMoveState, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified EntityMoveState message, length delimited. Does not implicitly {@link simplegoactor.client.EntityMoveState.verify|verify} messages.
             * @param message EntityMoveState message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IEntityMoveState, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an EntityMoveState message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns EntityMoveState
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.EntityMoveState;

            /**
             * Decodes an EntityMoveState message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns EntityMoveState
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.EntityMoveState;

            /**
             * Verifies an EntityMoveState message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an EntityMoveState message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns EntityMoveState
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.EntityMoveState;

            /**
             * Creates a plain object from an EntityMoveState message. Also converts values to other types if specified.
             * @param message EntityMoveState
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.EntityMoveState, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this EntityMoveState to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for EntityMoveState
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an EntityStatDelta. */
        interface IEntityStatDelta {

            /** EntityStatDelta entityId */
            entityId?: (number|null);

            /** EntityStatDelta heroId */
            heroId?: (number|null);

            /** EntityStatDelta level */
            level?: (number|null);

            /** EntityStatDelta camp */
            camp?: (number|null);

            /** EntityStatDelta hp */
            hp?: (number|null);

            /** EntityStatDelta hpMax */
            hpMax?: (number|null);

            /** EntityStatDelta mp */
            mp?: (number|null);

            /** EntityStatDelta mpMax */
            mpMax?: (number|null);

            /** EntityStatDelta shield */
            shield?: (number|null);

            /** EntityStatDelta shieldMax */
            shieldMax?: (number|null);

            /** EntityStatDelta moveSpeed */
            moveSpeed?: (number|null);

            /** EntityStatDelta alive */
            alive?: (boolean|null);

            /** EntityStatDelta respawnReadyMs */
            respawnReadyMs?: (number|Long|null);
        }

        /** Represents an EntityStatDelta. */
        class EntityStatDelta implements IEntityStatDelta {

            /**
             * Constructs a new EntityStatDelta.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IEntityStatDelta);

            /** EntityStatDelta entityId. */
            public entityId: number;

            /** EntityStatDelta heroId. */
            public heroId: number;

            /** EntityStatDelta level. */
            public level: number;

            /** EntityStatDelta camp. */
            public camp: number;

            /** EntityStatDelta hp. */
            public hp: number;

            /** EntityStatDelta hpMax. */
            public hpMax: number;

            /** EntityStatDelta mp. */
            public mp: number;

            /** EntityStatDelta mpMax. */
            public mpMax: number;

            /** EntityStatDelta shield. */
            public shield: number;

            /** EntityStatDelta shieldMax. */
            public shieldMax: number;

            /** EntityStatDelta moveSpeed. */
            public moveSpeed: number;

            /** EntityStatDelta alive. */
            public alive: boolean;

            /** EntityStatDelta respawnReadyMs. */
            public respawnReadyMs: (number|Long);

            /**
             * Creates a new EntityStatDelta instance using the specified properties.
             * @param [properties] Properties to set
             * @returns EntityStatDelta instance
             */
            public static create(properties?: simplegoactor.client.IEntityStatDelta): simplegoactor.client.EntityStatDelta;

            /**
             * Encodes the specified EntityStatDelta message. Does not implicitly {@link simplegoactor.client.EntityStatDelta.verify|verify} messages.
             * @param message EntityStatDelta message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IEntityStatDelta, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified EntityStatDelta message, length delimited. Does not implicitly {@link simplegoactor.client.EntityStatDelta.verify|verify} messages.
             * @param message EntityStatDelta message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IEntityStatDelta, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an EntityStatDelta message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns EntityStatDelta
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.EntityStatDelta;

            /**
             * Decodes an EntityStatDelta message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns EntityStatDelta
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.EntityStatDelta;

            /**
             * Verifies an EntityStatDelta message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an EntityStatDelta message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns EntityStatDelta
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.EntityStatDelta;

            /**
             * Creates a plain object from an EntityStatDelta message. Also converts values to other types if specified.
             * @param message EntityStatDelta
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.EntityStatDelta, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this EntityStatDelta to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for EntityStatDelta
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapStatusInfo. */
        interface IMapStatusInfo {

            /** MapStatusInfo statusId */
            statusId?: (number|null);

            /** MapStatusInfo code */
            code?: (string|null);

            /** MapStatusInfo name */
            name?: (string|null);

            /** MapStatusInfo category */
            category?: (string|null);

            /** MapStatusInfo stacks */
            stacks?: (number|null);

            /** MapStatusInfo remainMs */
            remainMs?: (number|Long|null);

            /** MapStatusInfo durationMs */
            durationMs?: (number|Long|null);

            /** MapStatusInfo sourceEntityId */
            sourceEntityId?: (number|null);
        }

        /** Represents a MapStatusInfo. */
        class MapStatusInfo implements IMapStatusInfo {

            /**
             * Constructs a new MapStatusInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapStatusInfo);

            /** MapStatusInfo statusId. */
            public statusId: number;

            /** MapStatusInfo code. */
            public code: string;

            /** MapStatusInfo name. */
            public name: string;

            /** MapStatusInfo category. */
            public category: string;

            /** MapStatusInfo stacks. */
            public stacks: number;

            /** MapStatusInfo remainMs. */
            public remainMs: (number|Long);

            /** MapStatusInfo durationMs. */
            public durationMs: (number|Long);

            /** MapStatusInfo sourceEntityId. */
            public sourceEntityId: number;

            /**
             * Creates a new MapStatusInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapStatusInfo instance
             */
            public static create(properties?: simplegoactor.client.IMapStatusInfo): simplegoactor.client.MapStatusInfo;

            /**
             * Encodes the specified MapStatusInfo message. Does not implicitly {@link simplegoactor.client.MapStatusInfo.verify|verify} messages.
             * @param message MapStatusInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapStatusInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapStatusInfo message, length delimited. Does not implicitly {@link simplegoactor.client.MapStatusInfo.verify|verify} messages.
             * @param message MapStatusInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapStatusInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapStatusInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapStatusInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapStatusInfo;

            /**
             * Decodes a MapStatusInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapStatusInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapStatusInfo;

            /**
             * Verifies a MapStatusInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapStatusInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapStatusInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapStatusInfo;

            /**
             * Creates a plain object from a MapStatusInfo message. Also converts values to other types if specified.
             * @param message MapStatusInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapStatusInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapStatusInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapStatusInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of an AbilityRuntimeInfo. */
        interface IAbilityRuntimeInfo {

            /** AbilityRuntimeInfo abilityId */
            abilityId?: (number|null);

            /** AbilityRuntimeInfo slot */
            slot?: (number|null);

            /** AbilityRuntimeInfo cdEndMs */
            cdEndMs?: (number|Long|null);

            /** AbilityRuntimeInfo cdTotalMs */
            cdTotalMs?: (number|null);

            /** AbilityRuntimeInfo charges */
            charges?: (number|null);

            /** AbilityRuntimeInfo maxCharges */
            maxCharges?: (number|null);

            /** AbilityRuntimeInfo chargeRecoverEndMs */
            chargeRecoverEndMs?: (number|Long|null);

            /** AbilityRuntimeInfo comboStage */
            comboStage?: (number|null);

            /** AbilityRuntimeInfo comboExpireMs */
            comboExpireMs?: (number|Long|null);

            /** AbilityRuntimeInfo toggleActive */
            toggleActive?: (boolean|null);

            /** AbilityRuntimeInfo isCasting */
            isCasting?: (boolean|null);
        }

        /** Represents an AbilityRuntimeInfo. */
        class AbilityRuntimeInfo implements IAbilityRuntimeInfo {

            /**
             * Constructs a new AbilityRuntimeInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IAbilityRuntimeInfo);

            /** AbilityRuntimeInfo abilityId. */
            public abilityId: number;

            /** AbilityRuntimeInfo slot. */
            public slot: number;

            /** AbilityRuntimeInfo cdEndMs. */
            public cdEndMs: (number|Long);

            /** AbilityRuntimeInfo cdTotalMs. */
            public cdTotalMs: number;

            /** AbilityRuntimeInfo charges. */
            public charges: number;

            /** AbilityRuntimeInfo maxCharges. */
            public maxCharges: number;

            /** AbilityRuntimeInfo chargeRecoverEndMs. */
            public chargeRecoverEndMs: (number|Long);

            /** AbilityRuntimeInfo comboStage. */
            public comboStage: number;

            /** AbilityRuntimeInfo comboExpireMs. */
            public comboExpireMs: (number|Long);

            /** AbilityRuntimeInfo toggleActive. */
            public toggleActive: boolean;

            /** AbilityRuntimeInfo isCasting. */
            public isCasting: boolean;

            /**
             * Creates a new AbilityRuntimeInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns AbilityRuntimeInfo instance
             */
            public static create(properties?: simplegoactor.client.IAbilityRuntimeInfo): simplegoactor.client.AbilityRuntimeInfo;

            /**
             * Encodes the specified AbilityRuntimeInfo message. Does not implicitly {@link simplegoactor.client.AbilityRuntimeInfo.verify|verify} messages.
             * @param message AbilityRuntimeInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IAbilityRuntimeInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified AbilityRuntimeInfo message, length delimited. Does not implicitly {@link simplegoactor.client.AbilityRuntimeInfo.verify|verify} messages.
             * @param message AbilityRuntimeInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IAbilityRuntimeInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes an AbilityRuntimeInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns AbilityRuntimeInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.AbilityRuntimeInfo;

            /**
             * Decodes an AbilityRuntimeInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns AbilityRuntimeInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.AbilityRuntimeInfo;

            /**
             * Verifies an AbilityRuntimeInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates an AbilityRuntimeInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns AbilityRuntimeInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.AbilityRuntimeInfo;

            /**
             * Creates a plain object from an AbilityRuntimeInfo message. Also converts values to other types if specified.
             * @param message AbilityRuntimeInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.AbilityRuntimeInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this AbilityRuntimeInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for AbilityRuntimeInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a CombatHitEvent. */
        interface ICombatHitEvent {

            /** CombatHitEvent sourceEntityId */
            sourceEntityId?: (number|null);

            /** CombatHitEvent targetEntityId */
            targetEntityId?: (number|null);

            /** CombatHitEvent abilityId */
            abilityId?: (number|null);

            /** CombatHitEvent value */
            value?: (number|null);

            /** CombatHitEvent isHeal */
            isHeal?: (boolean|null);

            /** CombatHitEvent isCrit */
            isCrit?: (boolean|null);

            /** CombatHitEvent isImmune */
            isImmune?: (boolean|null);

            /** CombatHitEvent isReflect */
            isReflect?: (boolean|null);

            /** CombatHitEvent absorbed */
            absorbed?: (number|null);

            /** CombatHitEvent lifesteal */
            lifesteal?: (number|null);

            /** CombatHitEvent damageType */
            damageType?: (string|null);

            /** CombatHitEvent killed */
            killed?: (boolean|null);

            /** CombatHitEvent label */
            label?: (string|null);
        }

        /** Represents a CombatHitEvent. */
        class CombatHitEvent implements ICombatHitEvent {

            /**
             * Constructs a new CombatHitEvent.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.ICombatHitEvent);

            /** CombatHitEvent sourceEntityId. */
            public sourceEntityId: number;

            /** CombatHitEvent targetEntityId. */
            public targetEntityId: number;

            /** CombatHitEvent abilityId. */
            public abilityId: number;

            /** CombatHitEvent value. */
            public value: number;

            /** CombatHitEvent isHeal. */
            public isHeal: boolean;

            /** CombatHitEvent isCrit. */
            public isCrit: boolean;

            /** CombatHitEvent isImmune. */
            public isImmune: boolean;

            /** CombatHitEvent isReflect. */
            public isReflect: boolean;

            /** CombatHitEvent absorbed. */
            public absorbed: number;

            /** CombatHitEvent lifesteal. */
            public lifesteal: number;

            /** CombatHitEvent damageType. */
            public damageType: string;

            /** CombatHitEvent killed. */
            public killed: boolean;

            /** CombatHitEvent label. */
            public label: string;

            /**
             * Creates a new CombatHitEvent instance using the specified properties.
             * @param [properties] Properties to set
             * @returns CombatHitEvent instance
             */
            public static create(properties?: simplegoactor.client.ICombatHitEvent): simplegoactor.client.CombatHitEvent;

            /**
             * Encodes the specified CombatHitEvent message. Does not implicitly {@link simplegoactor.client.CombatHitEvent.verify|verify} messages.
             * @param message CombatHitEvent message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.ICombatHitEvent, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified CombatHitEvent message, length delimited. Does not implicitly {@link simplegoactor.client.CombatHitEvent.verify|verify} messages.
             * @param message CombatHitEvent message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.ICombatHitEvent, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a CombatHitEvent message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns CombatHitEvent
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.CombatHitEvent;

            /**
             * Decodes a CombatHitEvent message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns CombatHitEvent
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.CombatHitEvent;

            /**
             * Verifies a CombatHitEvent message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a CombatHitEvent message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns CombatHitEvent
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.CombatHitEvent;

            /**
             * Creates a plain object from a CombatHitEvent message. Also converts values to other types if specified.
             * @param message CombatHitEvent
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.CombatHitEvent, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this CombatHitEvent to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for CombatHitEvent
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GameplayCueEvent. */
        interface IGameplayCueEvent {

            /** GameplayCueEvent cueId */
            cueId?: (string|null);

            /** GameplayCueEvent sourceEntityId */
            sourceEntityId?: (number|null);

            /** GameplayCueEvent targetEntityId */
            targetEntityId?: (number|null);

            /** GameplayCueEvent x */
            x?: (number|null);

            /** GameplayCueEvent y */
            y?: (number|null);

            /** GameplayCueEvent toX */
            toX?: (number|null);

            /** GameplayCueEvent toY */
            toY?: (number|null);

            /** GameplayCueEvent radius */
            radius?: (number|null);

            /** GameplayCueEvent angle */
            angle?: (number|null);

            /** GameplayCueEvent durationMs */
            durationMs?: (number|null);

            /** GameplayCueEvent chainPoints */
            chainPoints?: (number[]|null);
        }

        /** Represents a GameplayCueEvent. */
        class GameplayCueEvent implements IGameplayCueEvent {

            /**
             * Constructs a new GameplayCueEvent.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGameplayCueEvent);

            /** GameplayCueEvent cueId. */
            public cueId: string;

            /** GameplayCueEvent sourceEntityId. */
            public sourceEntityId: number;

            /** GameplayCueEvent targetEntityId. */
            public targetEntityId: number;

            /** GameplayCueEvent x. */
            public x: number;

            /** GameplayCueEvent y. */
            public y: number;

            /** GameplayCueEvent toX. */
            public toX: number;

            /** GameplayCueEvent toY. */
            public toY: number;

            /** GameplayCueEvent radius. */
            public radius: number;

            /** GameplayCueEvent angle. */
            public angle: number;

            /** GameplayCueEvent durationMs. */
            public durationMs: number;

            /** GameplayCueEvent chainPoints. */
            public chainPoints: number[];

            /**
             * Creates a new GameplayCueEvent instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GameplayCueEvent instance
             */
            public static create(properties?: simplegoactor.client.IGameplayCueEvent): simplegoactor.client.GameplayCueEvent;

            /**
             * Encodes the specified GameplayCueEvent message. Does not implicitly {@link simplegoactor.client.GameplayCueEvent.verify|verify} messages.
             * @param message GameplayCueEvent message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGameplayCueEvent, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GameplayCueEvent message, length delimited. Does not implicitly {@link simplegoactor.client.GameplayCueEvent.verify|verify} messages.
             * @param message GameplayCueEvent message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGameplayCueEvent, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GameplayCueEvent message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GameplayCueEvent
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GameplayCueEvent;

            /**
             * Decodes a GameplayCueEvent message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GameplayCueEvent
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GameplayCueEvent;

            /**
             * Verifies a GameplayCueEvent message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GameplayCueEvent message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GameplayCueEvent
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GameplayCueEvent;

            /**
             * Creates a plain object from a GameplayCueEvent message. Also converts values to other types if specified.
             * @param message GameplayCueEvent
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GameplayCueEvent, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GameplayCueEvent to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GameplayCueEvent
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapProjectileInfo. */
        interface IMapProjectileInfo {

            /** MapProjectileInfo projectileInstanceId */
            projectileInstanceId?: (number|null);

            /** MapProjectileInfo configId */
            configId?: (number|null);

            /** MapProjectileInfo ownerEntityId */
            ownerEntityId?: (number|null);

            /** MapProjectileInfo x */
            x?: (number|null);

            /** MapProjectileInfo y */
            y?: (number|null);

            /** MapProjectileInfo vx */
            vx?: (number|null);

            /** MapProjectileInfo vy */
            vy?: (number|null);

            /** MapProjectileInfo radius */
            radius?: (number|null);

            /** MapProjectileInfo cueId */
            cueId?: (string|null);
        }

        /** Represents a MapProjectileInfo. */
        class MapProjectileInfo implements IMapProjectileInfo {

            /**
             * Constructs a new MapProjectileInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapProjectileInfo);

            /** MapProjectileInfo projectileInstanceId. */
            public projectileInstanceId: number;

            /** MapProjectileInfo configId. */
            public configId: number;

            /** MapProjectileInfo ownerEntityId. */
            public ownerEntityId: number;

            /** MapProjectileInfo x. */
            public x: number;

            /** MapProjectileInfo y. */
            public y: number;

            /** MapProjectileInfo vx. */
            public vx: number;

            /** MapProjectileInfo vy. */
            public vy: number;

            /** MapProjectileInfo radius. */
            public radius: number;

            /** MapProjectileInfo cueId. */
            public cueId: string;

            /**
             * Creates a new MapProjectileInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapProjectileInfo instance
             */
            public static create(properties?: simplegoactor.client.IMapProjectileInfo): simplegoactor.client.MapProjectileInfo;

            /**
             * Encodes the specified MapProjectileInfo message. Does not implicitly {@link simplegoactor.client.MapProjectileInfo.verify|verify} messages.
             * @param message MapProjectileInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapProjectileInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapProjectileInfo message, length delimited. Does not implicitly {@link simplegoactor.client.MapProjectileInfo.verify|verify} messages.
             * @param message MapProjectileInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapProjectileInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapProjectileInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapProjectileInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapProjectileInfo;

            /**
             * Decodes a MapProjectileInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapProjectileInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapProjectileInfo;

            /**
             * Verifies a MapProjectileInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapProjectileInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapProjectileInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapProjectileInfo;

            /**
             * Creates a plain object from a MapProjectileInfo message. Also converts values to other types if specified.
             * @param message MapProjectileInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapProjectileInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapProjectileInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapProjectileInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a MapMagicFieldInfo. */
        interface IMapMagicFieldInfo {

            /** MapMagicFieldInfo fieldInstanceId */
            fieldInstanceId?: (number|null);

            /** MapMagicFieldInfo configId */
            configId?: (number|null);

            /** MapMagicFieldInfo ownerEntityId */
            ownerEntityId?: (number|null);

            /** MapMagicFieldInfo camp */
            camp?: (number|null);

            /** MapMagicFieldInfo x */
            x?: (number|null);

            /** MapMagicFieldInfo y */
            y?: (number|null);

            /** MapMagicFieldInfo radius */
            radius?: (number|null);

            /** MapMagicFieldInfo triggerMode */
            triggerMode?: (string|null);

            /** MapMagicFieldInfo armed */
            armed?: (boolean|null);

            /** MapMagicFieldInfo expireAtMs */
            expireAtMs?: (number|Long|null);

            /** MapMagicFieldInfo durationMs */
            durationMs?: (number|null);

            /** MapMagicFieldInfo cueId */
            cueId?: (string|null);
        }

        /** Represents a MapMagicFieldInfo. */
        class MapMagicFieldInfo implements IMapMagicFieldInfo {

            /**
             * Constructs a new MapMagicFieldInfo.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IMapMagicFieldInfo);

            /** MapMagicFieldInfo fieldInstanceId. */
            public fieldInstanceId: number;

            /** MapMagicFieldInfo configId. */
            public configId: number;

            /** MapMagicFieldInfo ownerEntityId. */
            public ownerEntityId: number;

            /** MapMagicFieldInfo camp. */
            public camp: number;

            /** MapMagicFieldInfo x. */
            public x: number;

            /** MapMagicFieldInfo y. */
            public y: number;

            /** MapMagicFieldInfo radius. */
            public radius: number;

            /** MapMagicFieldInfo triggerMode. */
            public triggerMode: string;

            /** MapMagicFieldInfo armed. */
            public armed: boolean;

            /** MapMagicFieldInfo expireAtMs. */
            public expireAtMs: (number|Long);

            /** MapMagicFieldInfo durationMs. */
            public durationMs: number;

            /** MapMagicFieldInfo cueId. */
            public cueId: string;

            /**
             * Creates a new MapMagicFieldInfo instance using the specified properties.
             * @param [properties] Properties to set
             * @returns MapMagicFieldInfo instance
             */
            public static create(properties?: simplegoactor.client.IMapMagicFieldInfo): simplegoactor.client.MapMagicFieldInfo;

            /**
             * Encodes the specified MapMagicFieldInfo message. Does not implicitly {@link simplegoactor.client.MapMagicFieldInfo.verify|verify} messages.
             * @param message MapMagicFieldInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IMapMagicFieldInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified MapMagicFieldInfo message, length delimited. Does not implicitly {@link simplegoactor.client.MapMagicFieldInfo.verify|verify} messages.
             * @param message MapMagicFieldInfo message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IMapMagicFieldInfo, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a MapMagicFieldInfo message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns MapMagicFieldInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.MapMagicFieldInfo;

            /**
             * Decodes a MapMagicFieldInfo message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns MapMagicFieldInfo
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.MapMagicFieldInfo;

            /**
             * Verifies a MapMagicFieldInfo message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a MapMagicFieldInfo message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns MapMagicFieldInfo
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.MapMagicFieldInfo;

            /**
             * Creates a plain object from a MapMagicFieldInfo message. Also converts values to other types if specified.
             * @param message MapMagicFieldInfo
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.MapMagicFieldInfo, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this MapMagicFieldInfo to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for MapMagicFieldInfo
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GasDebugSnapshot. */
        interface IGasDebugSnapshot {

            /** GasDebugSnapshot entityId */
            entityId?: (number|null);

            /** GasDebugSnapshot entityName */
            entityName?: (string|null);

            /** GasDebugSnapshot heroId */
            heroId?: (number|null);

            /** GasDebugSnapshot level */
            level?: (number|null);

            /** GasDebugSnapshot attrs */
            attrs?: (simplegoactor.client.IGasAttrDebug[]|null);

            /** GasDebugSnapshot tags */
            tags?: (simplegoactor.client.IGasTagDebug[]|null);

            /** GasDebugSnapshot statuses */
            statuses?: (simplegoactor.client.IMapStatusInfo[]|null);

            /** GasDebugSnapshot activeAbilityName */
            activeAbilityName?: (string|null);

            /** GasDebugSnapshot activeBtNode */
            activeBtNode?: (string|null);

            /** GasDebugSnapshot recentEvents */
            recentEvents?: (string[]|null);
        }

        /** Represents a GasDebugSnapshot. */
        class GasDebugSnapshot implements IGasDebugSnapshot {

            /**
             * Constructs a new GasDebugSnapshot.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGasDebugSnapshot);

            /** GasDebugSnapshot entityId. */
            public entityId: number;

            /** GasDebugSnapshot entityName. */
            public entityName: string;

            /** GasDebugSnapshot heroId. */
            public heroId: number;

            /** GasDebugSnapshot level. */
            public level: number;

            /** GasDebugSnapshot attrs. */
            public attrs: simplegoactor.client.IGasAttrDebug[];

            /** GasDebugSnapshot tags. */
            public tags: simplegoactor.client.IGasTagDebug[];

            /** GasDebugSnapshot statuses. */
            public statuses: simplegoactor.client.IMapStatusInfo[];

            /** GasDebugSnapshot activeAbilityName. */
            public activeAbilityName: string;

            /** GasDebugSnapshot activeBtNode. */
            public activeBtNode: string;

            /** GasDebugSnapshot recentEvents. */
            public recentEvents: string[];

            /**
             * Creates a new GasDebugSnapshot instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GasDebugSnapshot instance
             */
            public static create(properties?: simplegoactor.client.IGasDebugSnapshot): simplegoactor.client.GasDebugSnapshot;

            /**
             * Encodes the specified GasDebugSnapshot message. Does not implicitly {@link simplegoactor.client.GasDebugSnapshot.verify|verify} messages.
             * @param message GasDebugSnapshot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGasDebugSnapshot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GasDebugSnapshot message, length delimited. Does not implicitly {@link simplegoactor.client.GasDebugSnapshot.verify|verify} messages.
             * @param message GasDebugSnapshot message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGasDebugSnapshot, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GasDebugSnapshot message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GasDebugSnapshot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GasDebugSnapshot;

            /**
             * Decodes a GasDebugSnapshot message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GasDebugSnapshot
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GasDebugSnapshot;

            /**
             * Verifies a GasDebugSnapshot message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GasDebugSnapshot message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GasDebugSnapshot
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GasDebugSnapshot;

            /**
             * Creates a plain object from a GasDebugSnapshot message. Also converts values to other types if specified.
             * @param message GasDebugSnapshot
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GasDebugSnapshot, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GasDebugSnapshot to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GasDebugSnapshot
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GasAttrDebug. */
        interface IGasAttrDebug {

            /** GasAttrDebug attrId */
            attrId?: (string|null);

            /** GasAttrDebug baseValue */
            baseValue?: (number|null);

            /** GasAttrDebug finalValue */
            finalValue?: (number|null);

            /** GasAttrDebug modifiers */
            modifiers?: (string[]|null);
        }

        /** Represents a GasAttrDebug. */
        class GasAttrDebug implements IGasAttrDebug {

            /**
             * Constructs a new GasAttrDebug.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGasAttrDebug);

            /** GasAttrDebug attrId. */
            public attrId: string;

            /** GasAttrDebug baseValue. */
            public baseValue: number;

            /** GasAttrDebug finalValue. */
            public finalValue: number;

            /** GasAttrDebug modifiers. */
            public modifiers: string[];

            /**
             * Creates a new GasAttrDebug instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GasAttrDebug instance
             */
            public static create(properties?: simplegoactor.client.IGasAttrDebug): simplegoactor.client.GasAttrDebug;

            /**
             * Encodes the specified GasAttrDebug message. Does not implicitly {@link simplegoactor.client.GasAttrDebug.verify|verify} messages.
             * @param message GasAttrDebug message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGasAttrDebug, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GasAttrDebug message, length delimited. Does not implicitly {@link simplegoactor.client.GasAttrDebug.verify|verify} messages.
             * @param message GasAttrDebug message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGasAttrDebug, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GasAttrDebug message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GasAttrDebug
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GasAttrDebug;

            /**
             * Decodes a GasAttrDebug message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GasAttrDebug
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GasAttrDebug;

            /**
             * Verifies a GasAttrDebug message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GasAttrDebug message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GasAttrDebug
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GasAttrDebug;

            /**
             * Creates a plain object from a GasAttrDebug message. Also converts values to other types if specified.
             * @param message GasAttrDebug
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GasAttrDebug, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GasAttrDebug to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GasAttrDebug
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }

        /** Properties of a GasTagDebug. */
        interface IGasTagDebug {

            /** GasTagDebug tagId */
            tagId?: (string|null);

            /** GasTagDebug displayName */
            displayName?: (string|null);

            /** GasTagDebug refCount */
            refCount?: (number|null);

            /** GasTagDebug parents */
            parents?: (string[]|null);
        }

        /** Represents a GasTagDebug. */
        class GasTagDebug implements IGasTagDebug {

            /**
             * Constructs a new GasTagDebug.
             * @param [properties] Properties to set
             */
            constructor(properties?: simplegoactor.client.IGasTagDebug);

            /** GasTagDebug tagId. */
            public tagId: string;

            /** GasTagDebug displayName. */
            public displayName: string;

            /** GasTagDebug refCount. */
            public refCount: number;

            /** GasTagDebug parents. */
            public parents: string[];

            /**
             * Creates a new GasTagDebug instance using the specified properties.
             * @param [properties] Properties to set
             * @returns GasTagDebug instance
             */
            public static create(properties?: simplegoactor.client.IGasTagDebug): simplegoactor.client.GasTagDebug;

            /**
             * Encodes the specified GasTagDebug message. Does not implicitly {@link simplegoactor.client.GasTagDebug.verify|verify} messages.
             * @param message GasTagDebug message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encode(message: simplegoactor.client.IGasTagDebug, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Encodes the specified GasTagDebug message, length delimited. Does not implicitly {@link simplegoactor.client.GasTagDebug.verify|verify} messages.
             * @param message GasTagDebug message or plain object to encode
             * @param [writer] Writer to encode to
             * @returns Writer
             */
            public static encodeDelimited(message: simplegoactor.client.IGasTagDebug, writer?: $protobuf.Writer): $protobuf.Writer;

            /**
             * Decodes a GasTagDebug message from the specified reader or buffer.
             * @param reader Reader or buffer to decode from
             * @param [length] Message length if known beforehand
             * @returns GasTagDebug
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decode(reader: ($protobuf.Reader|Uint8Array), length?: number): simplegoactor.client.GasTagDebug;

            /**
             * Decodes a GasTagDebug message from the specified reader or buffer, length delimited.
             * @param reader Reader or buffer to decode from
             * @returns GasTagDebug
             * @throws {Error} If the payload is not a reader or valid buffer
             * @throws {$protobuf.util.ProtocolError} If required fields are missing
             */
            public static decodeDelimited(reader: ($protobuf.Reader|Uint8Array)): simplegoactor.client.GasTagDebug;

            /**
             * Verifies a GasTagDebug message.
             * @param message Plain object to verify
             * @returns `null` if valid, otherwise the reason why it is not
             */
            public static verify(message: { [k: string]: any }): (string|null);

            /**
             * Creates a GasTagDebug message from a plain object. Also converts values to their respective internal types.
             * @param object Plain object
             * @returns GasTagDebug
             */
            public static fromObject(object: { [k: string]: any }): simplegoactor.client.GasTagDebug;

            /**
             * Creates a plain object from a GasTagDebug message. Also converts values to other types if specified.
             * @param message GasTagDebug
             * @param [options] Conversion options
             * @returns Plain object
             */
            public static toObject(message: simplegoactor.client.GasTagDebug, options?: $protobuf.IConversionOptions): { [k: string]: any };

            /**
             * Converts this GasTagDebug to JSON.
             * @returns JSON object
             */
            public toJSON(): { [k: string]: any };

            /**
             * Gets the default type url for GasTagDebug
             * @param [typeUrlPrefix] your custom typeUrlPrefix(default "type.googleapis.com")
             * @returns The default type url
             */
            public static getTypeUrl(typeUrlPrefix?: string): string;
        }
    }
}
