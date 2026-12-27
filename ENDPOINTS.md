<!-- markdownlint-disable MD013 -->

# API Endpoints

| Method | Route | Description | Guest | Member | Admin |
| --- | --- | --- | :---: | :---: | :---: |
| `POST` | `/auth/register` | Register | ✅ | ❌ | ❌ |
| `POST` | `/auth/login` | Login | ✅ | ✅ | ✅ |
| `GET` | `/auth/test` | Check valid session | ❌ | ✅ | ✅ |
| `POST` | `/listings` | *Create* listing | ❌ | ✅ | ✅ |
| `GET` | `/listings/:id` | *Read* listing | ✅ | ✅ | ✅ |
| `GET` | `/listings` | *Read* all listings (pagination, sort, filter) | ✅ | ✅ | ✅ |
| `GET` | `/listings/landing` | *Read* listings for landing page | ✅ | ✅ | ✅ |
| `PATCH` | `/listings/:id` | *Update* listing | ❌ | ✅ If owner | ✅ |
| `DELETE` | `/listings/:id` | *Delete* listing | ❌ | ✅ If owner | ✅ |
| `POST` | `/categories` | *Create* category | ❌ | ❌ | ✅ |
| `GET` | `/categories` | *Read* all categories | ✅ | ✅ | ✅ |
| `PATCH` | `/categories/:id` | *Update* category | ❌ | ❌ | ✅ |
| `DELETE` | `/categories/:id` | *Delete* category | ❌ | ❌ | ✅ |
| `GET` | `/users` | *Read* all users (pagination, sort, filter) | ❌ | ❌ | ✅ |
| `GET` | `/users/:id` | *Read* account[^1] | ✅ Preview if private | ✅ Preview if private and not following | ✅ |
| `PATCH` | `/users/:id` | *Update* account | ❌ | ✅ If owner | ✅ |
| `PATCH` | `/users/:id/role` | *Update* role | ❌ | ❌ | ✅ |
| `DELETE` | `/users/:id` | *Delete* account | ❌ | ✅ If owner | ✅ |
| `GET` | `/users/me` | *Read* own account | ❌ | ✅ | ✅ |
| `PATCH` | `/users/me` | *Update* own account | ❌ | ✅ | ✅ |
| `DELETE` | `/users/me` | *Delete* own account | ❌ | ✅ | ✅ |
| `POST` | `/users/:id/follow` | Follow user | ❌ | ✅ | ✅ |
| `DELETE` | `/users/:id/follow` | Unfollow user | ❌ | ✅ | ✅ |
| `GET` | `/users/me/followers` | *Read* own followers | ❌ | ✅ | ✅ |
| `GET` | `/users/me/following` | *Read* own following | ❌ | ✅ | ✅ |

[^1]: If the account is private, **Guests** and **Members** who are not following the account receive a limited preview. Full account details are returned only if the account is public, or if the requester is the owner, a follower, or an **Admin**.
