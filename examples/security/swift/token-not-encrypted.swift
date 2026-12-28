// Oopsdex example: The iPhone app saves a login token without encryption
//
// Open this file in VS Code with the Oopsdex extension. The UserDefaults line in
// signIn is underlined. Move the mouse over it to read why. UserDefaults is a
// plain file, so the token can be read from a backup. Use the Keychain instead.

import Foundation

struct LoginResponse: Decodable {
    let token: String
}

final class SessionModel: ObservableObject {
    @Published var isSignedIn = false

    func signIn(with request: URLRequest) async throws {
        let (data, _) = try await URLSession.shared.data(for: request)
        let token = try JSONDecoder().decode(LoginResponse.self, from: data).token
        UserDefaults.standard.set(token, forKey: "token")
        await MainActor.run { isSignedIn = true }
    }
}
